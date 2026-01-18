package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type cmdargs struct {
	input  string
	output string
}

func get_args(args []string) *cmdargs {
	var size int = len(args)
	if size == 1 {
		log.Fatal("md++: Please provide an input file via string.\nFor example: ./mdpp 'README.mdpp'")
	}

	c := cmdargs{input: args[1]}
	if size > 2 {
		c.output = args[2]
	} else {
		c.output = strings.Replace(c.input, ".mdpp", ".md", 1)
	}
	return &c
}

func unquote(s string) string {
	return strings.Trim(s, `"'`)
}

type mdpp_const interface {
	~int | ~string | ~float64
}

type mdpp_include_desc struct {
	path        string
	lines_start int
	lines_end   int
	lang        string
}

type mdpp_include_value struct {
	desc    mdpp_include_desc
	display string
	lines   int
}

type mdpp_state struct {
	consts map[string]any
	// keyed by var name
	includes map[string]*mdpp_include_value
	out_buf  []string
}

func mdpp_set[T mdpp_const](m *mdpp_state, k string, v T) {
	m.consts[k] = v
}

func (m *mdpp_state) include(fields []string) {
	if len(fields) < 2 {
		log.Fatal("`::include` requires a path")
	}

	path := unquote(fields[1])

	// default the var name to the filename
	varName := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))

	// default values
	desc := mdpp_include_desc{
		lines_start: 0,
		lines_end:   0,
		lang:        "txt",
	}

	for i := 2; i < len(fields); i++ {
		kv := strings.SplitN(fields[i], "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "var":
			varName = kv[1]
		case "lang":
			// later
		case "lines":
			// later (like 10..~)
		}
	}

	desc.path = path
	m.includes[varName] = &mdpp_include_value{
		desc: desc,
	}
}

// TODO: include_display() + include_lines(), then read runtime calls that are in ${...}

func (m *mdpp_state) interpret_line(line string) {
	if line == "" {
		m.out_buf = append(m.out_buf, "")
		return
	}

	fields := strings.Fields(line)
	if len(fields) == 0 {
		m.out_buf = append(m.out_buf, "")
		return
	}

	switch fields[0] {
	case "::set":
		mdpp_set(m, fields[1], fields[2])
	case "::include":
		m.include(fields)
	case "//":
		// do nothing
	default:
		m.out_buf = append(m.out_buf, line)
	}
}

func (m *mdpp_state) compile_output(path string) {
	f, err := os.Create(path)
	check(err)
	defer f.Close()

	for _, v := range m.out_buf {
		_, err := f.WriteString(v + "\n")
		check(err)
	}
}

func (m *mdpp_state) print_outbuf() {
	for _, v := range m.out_buf {
		fmt.Print(v)
	}
}

func main() {
	args := get_args(os.Args)
	file, err := os.Open(args.input)
	if err != nil {
		log.Fatalf("Failed to open file: %s", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	mdpp := mdpp_state{
		consts:   make(map[string]any),
		includes: make(map[string]*mdpp_include_value),
		out_buf:  make([]string, 0),
	}

	for scanner.Scan() {
		line := scanner.Text()

		mdpp.interpret_line(line)
	}

	mdpp.compile_output(args.output)
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
