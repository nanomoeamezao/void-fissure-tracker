package main

import (
	"fmt"
	"go/format"
	"os"
	"strconv"
	"strings"
)

func main() {
	var b strings.Builder
	b.WriteString("package assets\n\nvar Files=map[string]string{\n")
	for _, path := range []string{"data/solNodes.json", "data/missionTypes.json", "data/source.json", "data/LICENSE", "ui/index.html", "ui/app.js", "ui/style.css"} {
		data, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		fmt.Fprintf(&b, "%q:%s,\n", path, strconv.Quote(strings.ReplaceAll(string(data), "\r\n", "\n")))
	}
	b.WriteString("}\n")
	src, err := format.Source([]byte(b.String()))
	if err != nil {
		panic(err)
	}
	if err = os.MkdirAll("internal/assets", 0755); err != nil {
		panic(err)
	}
	if err = os.WriteFile("internal/assets/bundle_gen.go", src, 0644); err != nil {
		panic(err)
	}
}
