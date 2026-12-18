package main

import (
	"errors"
	"fmt"
	"log"
	"maps"
	"mime/multipart"
	"os"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ibisko/huhuvps/internal/router"
)

// tree 按路径段嵌套路由，叶子是 router.Route。
type tree map[string]any

// options 是 _func 第二个参数的类型。
const options = `{
  query?: Record<string, string>;
  headers?: Record<string, string>;
  signal?: AbortSignal;
  timeout?: number;
  skipRefreshToken?: boolean;
}`

// ts 返回 t 对应的 TS 类型，ind 是右花括号的缩进；json 标签带 omitempty 的字段输出成可选的。
func ts(t reflect.Type, ind string) string {
	switch {
	case t.Kind() == reflect.String:
		return "string"
	case t == reflect.TypeFor[time.Time]():
		return "Date"
	case t == reflect.TypeFor[[]byte]():
		return "Blob"
	case t == reflect.TypeFor[*multipart.FileHeader]():
		return "File"
	case t.Kind() == reflect.Bool:
		return "boolean"
	case reflect.Int <= t.Kind() && t.Kind() <= reflect.Float64:
		return "number"
	case t.Kind() == reflect.Slice:
		return ts(t.Elem(), ind) + "[]"
	case t.Kind() == reflect.Pointer:
		return ts(t.Elem(), ind) + " | null"
	}
	var b strings.Builder
	b.WriteString("{\n")
	for f := range t.Fields() {
		name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
		b.WriteString(ind)
		b.WriteString("  ")
		b.WriteString(name)
		if strings.Contains(opts, "omitempty") {
			b.WriteString("?")
		}
		b.WriteString(": ")
		b.WriteString(ts(f.Type, ind+"  "))
		b.WriteString(";\n")
	}
	b.WriteString(ind)
	b.WriteString("}")
	return b.String()
}

// write 输出子树，ind 是当前层键名的缩进。
func (n tree) write(b *strings.Builder, ind string) {
	for _, k := range slices.Sorted(maps.Keys(n)) {
		fmt.Fprintf(b, "%s%s: {\n", ind, k)
		if sub, ok := n[k].(tree); ok {
			sub.write(b, ind+"  ")
		} else {
			r, in := n[k].(router.Route), ind+"  "
			resp := ts(r.Resp, in+"  ")
			if strings.EqualFold(r.Method, router.MethodDownload) {
				resp = "Response"
			}
			fmt.Fprintf(b, `%s_method: %q;
%s_func: (params: %s, options?: %s) => Promise<%s>;
`, in, strings.ToLower(r.Method), in, ts(r.Req, in+"  "), strings.ReplaceAll(options, "\n", "\n"+in), resp)
		}
		fmt.Fprintf(b, "%s};\n", ind)
	}
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	router.Setup("")
	root := tree{}
	for _, r := range router.Routes {
		segs := strings.Split(strings.Trim(r.Path, "/"), "/")
		n := root
		for _, s := range segs[:len(segs)-1] {
			if n[s] == nil {
				n[s] = tree{}
			}
			n = n[s].(tree)
		}
		n[segs[len(segs)-1]] = r
	}

	var b strings.Builder
	b.WriteString(`import { ReplaceSpecificLeaf } from "@packages/tsrouter/server";
declare const routerTree: {
`)
	root.write(&b, "  ")
	b.WriteString(`};
type AppRouter = ReplaceSpecificLeaf<typeof routerTree>;
export type { AppRouter };
`)
	if err := errors.Join(os.MkdirAll("dist", 0o755), os.WriteFile("dist/main.d.mts", []byte(b.String()), 0o644)); err != nil {
		log.Fatal(err)
	}
}
