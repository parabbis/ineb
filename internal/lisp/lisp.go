package lisp

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Value interface {
	String() string
}

type Symbol string

func (s Symbol) String() string { return string(s) }

type Number int

func (n Number) String() string { return strconv.Itoa(int(n)) }

type Str string

func (s Str) String() string { return string(s) }

type List []Value

func (l List) String() string {
	parts := make([]string, len(l))
	for i, v := range l {
		parts[i] = v.String()
	}
	return "(" + strings.Join(parts, " ") + ")"
}

type Bool bool

func (b Bool) String() string {
	if b {
		return "#t"
	}
	return "#f"
}

type Nil struct{}

func (Nil) String() string { return "()" }

var nilValue Value = Nil{}

type Builtin struct {
	name string
	fn   func([]Value) (Value, error)
}

func (b Builtin) String() string { return "<builtin " + b.name + ">" }

type Closure struct {
	params []string
	body   []Value
	env    *Env
}

func (Closure) String() string { return "<lambda>" }

type Env struct {
	parent  *Env
	vars    map[string]Value
	recipes map[string][]Value
}

func newEnv(parent *Env) *Env {
	recipes := map[string][]Value{}
	if parent != nil {
		recipes = parent.recipes
	}
	return &Env{parent: parent, vars: make(map[string]Value), recipes: recipes}
}

func (e *Env) define(name string, v Value) { e.vars[name] = v }

func (e *Env) lookup(name string) (Value, bool) {
	for env := e; env != nil; env = env.parent {
		if v, ok := env.vars[name]; ok {
			return v, true
		}
	}
	return nil, false
}

func (e *Env) set(name string, v Value) bool {
	for env := e; env != nil; env = env.parent {
		if _, ok := env.vars[name]; ok {
			env.vars[name] = v
			return true
		}
	}
	return false
}

type token struct {
	kind string
	text string
}

func tokenize(src string) ([]token, error) {
	var toks []token
	r := []rune(src)
	for i := 0; i < len(r); {
		c := r[i]
		switch {
		case unicode.IsSpace(c):
			i++
		case c == ';':
			for i < len(r) && r[i] != '\n' {
				i++
			}
		case c == '(':
			toks = append(toks, token{kind: "(", text: "("})
			i++
		case c == ')':
			toks = append(toks, token{kind: ")", text: ")"})
			i++
		case c == '\'':
			toks = append(toks, token{kind: "quote", text: "'"})
			i++
		case c == '"':
			i++
			var b strings.Builder
			closed := false
			for i < len(r) {
				ch := r[i]
				if ch == '"' {
					i++
					closed = true
					break
				}
				if ch == '\\' && i+1 < len(r) {
					i++
					switch r[i] {
					case 'n':
						b.WriteByte('\n')
					case 't':
						b.WriteByte('\t')
					case 'r':
						b.WriteByte('\r')
					case '"':
						b.WriteByte('"')
					case '\\':
						b.WriteByte('\\')
					default:
						b.WriteRune(r[i])
					}
					i++
					continue
				}
				b.WriteRune(ch)
				i++
			}
			if !closed {
				return nil, fmt.Errorf("unterminated string")
			}
			toks = append(toks, token{kind: "str", text: b.String()})
		default:
			start := i
			for i < len(r) && !unicode.IsSpace(r[i]) && r[i] != '(' && r[i] != ')' && r[i] != '\'' && r[i] != ';' && r[i] != '"' {
				i++
			}
			text := string(r[start:i])
			if n, err := strconv.Atoi(text); err == nil {
				toks = append(toks, token{kind: "num", text: strconv.Itoa(n)})
			} else {
				toks = append(toks, token{kind: "sym", text: text})
			}
		}
	}
	return toks, nil
}

func parseAll(src string) ([]Value, error) {
	toks, err := tokenize(src)
	if err != nil {
		return nil, err
	}
	var vals []Value
	for len(toks) > 0 {
		v, rest, err := parseExpr(toks)
		if err != nil {
			return nil, err
		}
		vals = append(vals, v)
		toks = rest
	}
	return vals, nil
}

func parseExpr(toks []token) (Value, []token, error) {
	if len(toks) == 0 {
		return nil, nil, fmt.Errorf("unexpected end of input")
	}
	t := toks[0]
	switch t.kind {
	case "num":
		n, err := strconv.Atoi(t.text)
		if err != nil {
			return nil, nil, err
		}
		return Number(n), toks[1:], nil
	case "str":
		return Str(t.text), toks[1:], nil
	case "sym":
		return Symbol(t.text), toks[1:], nil
	case "quote":
		v, rest, err := parseExpr(toks[1:])
		if err != nil {
			return nil, nil, err
		}
		return List{Symbol("quote"), v}, rest, nil
	case "(":
		var items []Value
		rest := toks[1:]
		for {
			if len(rest) == 0 {
				return nil, nil, fmt.Errorf("unterminated list")
			}
			if rest[0].kind == ")" {
				return List(items), rest[1:], nil
			}
			v, next, err := parseExpr(rest)
			if err != nil {
				return nil, nil, err
			}
			items = append(items, v)
			rest = next
		}
	case ")":
		return nil, nil, fmt.Errorf("unexpected )")
	default:
		return nil, nil, fmt.Errorf("unexpected token %q", t.text)
	}
}

func truthy(v Value) bool {
	if b, ok := v.(Bool); ok {
		return bool(b)
	}
	if _, ok := v.(Nil); ok {
		return false
	}
	return true
}

func evalBody(body []Value, env *Env) (Value, error) {
	var result Value = nilValue
	for _, v := range body {
		next, err := eval(v, env)
		if err != nil {
			return nil, err
		}
		result = next
	}
	return result, nil
}

func eval(v Value, env *Env) (Value, error) {
	switch x := v.(type) {
	case Symbol:
		got, ok := env.lookup(string(x))
		if !ok {
			return nil, fmt.Errorf("unbound symbol %q", string(x))
		}
		return got, nil
	case List:
		if len(x) == 0 {
			return nilValue, nil
		}
		if s, ok := x[0].(Symbol); ok {
			if result, handled, err := evalSpecial(string(s), x[1:], env); handled {
				return result, err
			}
		}
		fn, err := eval(x[0], env)
		if err != nil {
			return nil, err
		}
		args := make([]Value, len(x)-1)
		for i, arg := range x[1:] {
			av, err := eval(arg, env)
			if err != nil {
				return nil, err
			}
			args[i] = av
		}
		return apply(fn, args)
	default:
		return v, nil
	}
}

func lambdaFrom(params Value, body []Value, env *Env, name string) (Closure, error) {
	list, ok := params.(List)
	if !ok {
		return Closure{}, fmt.Errorf("%s: parameters must be a list", name)
	}
	names := make([]string, 0, len(list))
	for _, p := range list {
		s, ok := p.(Symbol)
		if !ok {
			return Closure{}, fmt.Errorf("%s: invalid parameter %s", name, p.String())
		}
		names = append(names, string(s))
	}
	return Closure{params: names, body: body, env: env}, nil
}

func recipeName(v Value) (string, error) {
	switch value := v.(type) {
	case Symbol:
		return string(value), nil
	case Str:
		return string(value), nil
	default:
		return "", fmt.Errorf("recipe name must be a symbol or string, got %s", v.String())
	}
}

func loadRecipe(path string) ([]Value, error) {
	if filepath.Ext(path) == "" {
		path += ".il"
	}
	data, err := os.ReadFile(path)
	if err != nil && os.IsNotExist(err) && !strings.ContainsAny(path, "/\\") {
		alt := filepath.Join("recipes", path)
		if altData, altErr := os.ReadFile(alt); altErr == nil {
			data, err = altData, nil
		}
	}
	if err != nil {
		return nil, fmt.Errorf("load!: %w", err)
	}
	forms, err := parseAll(string(data))
	if err != nil {
		return nil, fmt.Errorf("load! %q: %w", path, err)
	}
	return forms, nil
}

func evalSpecial(name string, args []Value, env *Env) (Value, bool, error) {
	switch name {
	case "quote":
		if len(args) != 1 {
			return nil, true, fmt.Errorf("quote expects 1 argument")
		}
		return args[0], true, nil
	case "if":
		if len(args) < 2 || len(args) > 3 {
			return nil, true, fmt.Errorf("if expects 2 or 3 arguments")
		}
		c, err := eval(args[0], env)
		if err != nil {
			return nil, true, err
		}
		if truthy(c) {
			v, err := eval(args[1], env)
			return v, true, err
		}
		if len(args) == 3 {
			v, err := eval(args[2], env)
			return v, true, err
		}
		return nilValue, true, nil
	case "when", "unless":
		if len(args) < 1 {
			return nil, true, fmt.Errorf("%s expects at least 1 argument", name)
		}
		c, err := eval(args[0], env)
		if err != nil {
			return nil, true, err
		}
		active := truthy(c)
		if name == "unless" {
			active = !active
		}
		if !active {
			return nilValue, true, nil
		}
		v, err := evalBody(args[1:], env)
		return v, true, err
	case "define":
		if len(args) < 2 {
			return nil, true, fmt.Errorf("define expects at least 2 arguments")
		}
		switch target := args[0].(type) {
		case Symbol:
			v, err := eval(args[1], env)
			if err != nil {
				return nil, true, err
			}
			env.define(string(target), v)
			return v, true, nil
		case List:
			if len(target) == 0 {
				return nil, true, fmt.Errorf("define: invalid function signature")
			}
			fn, ok := target[0].(Symbol)
			if !ok {
				return nil, true, fmt.Errorf("define: invalid function name")
			}
			c, err := lambdaFrom(List(target[1:]), args[1:], env, "define")
			if err != nil {
				return nil, true, err
			}
			env.define(string(fn), c)
			return c, true, nil
		default:
			return nil, true, fmt.Errorf("define: invalid target")
		}
	case "lambda":
		if len(args) < 1 {
			return nil, true, fmt.Errorf("lambda expects a parameter list")
		}
		c, err := lambdaFrom(args[0], args[1:], env, "lambda")
		return c, true, err
	case "let":
		if len(args) < 1 {
			return nil, true, fmt.Errorf("let expects a binding list")
		}
		bindings, ok := args[0].(List)
		if !ok {
			return nil, true, fmt.Errorf("let: bindings must be a list")
		}
		local := newEnv(env)
		for _, binding := range bindings {
			b, ok := binding.(List)
			if !ok || len(b) != 2 {
				return nil, true, fmt.Errorf("let: invalid binding")
			}
			name, ok := b[0].(Symbol)
			if !ok {
				return nil, true, fmt.Errorf("let: invalid binding name")
			}
			v, err := eval(b[1], env)
			if err != nil {
				return nil, true, err
			}
			local.define(string(name), v)
		}
		v, err := evalBody(args[1:], local)
		return v, true, err
	case "set!":
		if len(args) != 2 {
			return nil, true, fmt.Errorf("set! expects 2 arguments")
		}
		name, ok := args[0].(Symbol)
		if !ok {
			return nil, true, fmt.Errorf("set!: invalid target")
		}
		v, err := eval(args[1], env)
		if err != nil {
			return nil, true, err
		}
		if !env.set(string(name), v) {
			return nil, true, fmt.Errorf("set!: unbound symbol %q", string(name))
		}
		return v, true, nil
	case "begin":
		v, err := evalBody(args, env)
		return v, true, err
	case "and":
		var result Value = Bool(true)
		for _, arg := range args {
			v, err := eval(arg, env)
			if err != nil {
				return nil, true, err
			}
			if !truthy(v) {
				return v, true, nil
			}
			result = v
		}
		return result, true, nil
	case "or":
		for _, arg := range args {
			v, err := eval(arg, env)
			if err != nil {
				return nil, true, err
			}
			if truthy(v) {
				return v, true, nil
			}
		}
		return nilValue, true, nil
	case "cond":
		for _, clause := range args {
			c, ok := clause.(List)
			if !ok || len(c) == 0 {
				return nil, true, fmt.Errorf("cond: clause must be a non-empty list")
			}
			if s, ok := c[0].(Symbol); ok && string(s) == "else" {
				v, err := evalBody(c[1:], env)
				return v, true, err
			}
			test, err := eval(c[0], env)
			if err != nil {
				return nil, true, err
			}
			if truthy(test) {
				v, err := evalBody(c[1:], env)
				return v, true, err
			}
		}
		return nilValue, true, nil
	case "load!":
		if len(args) != 2 {
			return nil, true, fmt.Errorf("load! expects a path and a recipe name")
		}
		pathValue, err := eval(args[0], env)
		if err != nil {
			return nil, true, err
		}
		path, err := toString("load!", pathValue)
		if err != nil {
			return nil, true, err
		}
		recipe, err := recipeName(args[1])
		if err != nil {
			return nil, true, err
		}
		body, err := loadRecipe(path)
		if err != nil {
			return nil, true, err
		}
		env.recipes[recipe] = body
		return Str(recipe), true, nil
	case "run!":
		if len(args) != 1 {
			return nil, true, fmt.Errorf("run! expects a recipe name")
		}
		recipe, err := recipeName(args[0])
		if err != nil {
			return nil, true, err
		}
		body, ok := env.recipes[recipe]
		if !ok {
			return nil, true, fmt.Errorf("run!: no recipe named %q", recipe)
		}
		v, err := evalBody(body, env)
		return v, true, err
	}
	return nil, false, nil
}

func apply(fn Value, args []Value) (Value, error) {
	switch f := fn.(type) {
	case Builtin:
		return f.fn(args)
	case Closure:
		if len(args) != len(f.params) {
			return nil, fmt.Errorf("lambda expects %d argument(s), got %d", len(f.params), len(args))
		}
		local := newEnv(f.env)
		for i, p := range f.params {
			local.define(p, args[i])
		}
		return evalBody(f.body, local)
	default:
		return nil, fmt.Errorf("not a function: %s", fn.String())
	}
}

func lispArgs(name string, args []Value, n int) error {
	if len(args) != n {
		return fmt.Errorf("%s expects %d argument(s), got %d", name, n, len(args))
	}
	return nil
}

func lispMinArgs(name string, args []Value, n int) error {
	if len(args) < n {
		return fmt.Errorf("%s expects at least %d argument(s), got %d", name, n, len(args))
	}
	return nil
}

func toNumber(name string, v Value) (int, error) {
	n, ok := v.(Number)
	if !ok {
		return 0, fmt.Errorf("%s: expected number, got %s", name, v.String())
	}
	return int(n), nil
}

func toString(name string, v Value) (string, error) {
	s, ok := v.(Str)
	if !ok {
		return "", fmt.Errorf("%s: expected string, got %s", name, v.String())
	}
	return string(s), nil
}

func toList(name string, v Value) (List, error) {
	l, ok := v.(List)
	if !ok {
		return nil, fmt.Errorf("%s: expected list, got %s", name, v.String())
	}
	return l, nil
}

func NewEnv(buf *strings.Builder, out io.Writer, pinyinLookup func(string) (string, bool)) *Env {
	env := newEnv(nil)
	env.define("#t", Bool(true))
	env.define("#f", Bool(false))
	add := func(name string, fn func([]Value) (Value, error)) {
		env.define(name, Builtin{name: name, fn: fn})
	}

	add("+", func(args []Value) (Value, error) {
		sum := 0
		for _, a := range args {
			n, err := toNumber("+", a)
			if err != nil {
				return nil, err
			}
			sum += n
		}
		return Number(sum), nil
	})
	add("-", func(args []Value) (Value, error) {
		if err := lispMinArgs("-", args, 1); err != nil {
			return nil, err
		}
		n, err := toNumber("-", args[0])
		if err != nil {
			return nil, err
		}
		if len(args) == 1 {
			return Number(-n), nil
		}
		for _, a := range args[1:] {
			m, err := toNumber("-", a)
			if err != nil {
				return nil, err
			}
			n -= m
		}
		return Number(n), nil
	})
	add("*", func(args []Value) (Value, error) {
		product := 1
		for _, a := range args {
			n, err := toNumber("*", a)
			if err != nil {
				return nil, err
			}
			product *= n
		}
		return Number(product), nil
	})
	add("/", func(args []Value) (Value, error) {
		if err := lispMinArgs("/", args, 1); err != nil {
			return nil, err
		}
		n, err := toNumber("/", args[0])
		if err != nil {
			return nil, err
		}
		for _, a := range args[1:] {
			m, err := toNumber("/", a)
			if err != nil {
				return nil, err
			}
			if m == 0 {
				return nil, fmt.Errorf("/: division by zero")
			}
			n /= m
		}
		return Number(n), nil
	})
	add("mod", func(args []Value) (Value, error) {
		if err := lispArgs("mod", args, 2); err != nil {
			return nil, err
		}
		a, err := toNumber("mod", args[0])
		if err != nil {
			return nil, err
		}
		b, err := toNumber("mod", args[1])
		if err != nil {
			return nil, err
		}
		if b == 0 {
			return nil, fmt.Errorf("mod: division by zero")
		}
		return Number(a % b), nil
	})
	add("abs", func(args []Value) (Value, error) {
		if err := lispArgs("abs", args, 1); err != nil {
			return nil, err
		}
		n, err := toNumber("abs", args[0])
		if err != nil {
			return nil, err
		}
		if n < 0 {
			n = -n
		}
		return Number(n), nil
	})
	for _, op := range []struct {
		name string
		cmp  func(int, int) bool
	}{
		{"=", func(a, b int) bool { return a == b }},
		{"<", func(a, b int) bool { return a < b }},
		{">", func(a, b int) bool { return a > b }},
		{"<=", func(a, b int) bool { return a <= b }},
		{">=", func(a, b int) bool { return a >= b }},
	} {
		add(op.name, compareBuiltin(op.name, op.cmp))
	}

	add("concat", func(args []Value) (Value, error) {
		var b strings.Builder
		for _, a := range args {
			b.WriteString(a.String())
		}
		return Str(b.String()), nil
	})
	add("str", func(args []Value) (Value, error) {
		if err := lispArgs("str", args, 1); err != nil {
			return nil, err
		}
		return Str(args[0].String()), nil
	})
	add("strlen", func(args []Value) (Value, error) {
		if err := lispArgs("strlen", args, 1); err != nil {
			return nil, err
		}
		s, err := toString("strlen", args[0])
		if err != nil {
			return nil, err
		}
		return Number(utf8.RuneCountInString(s)), nil
	})
	add("substr", func(args []Value) (Value, error) {
		if len(args) < 2 || len(args) > 3 {
			return nil, fmt.Errorf("substr expects 2 or 3 arguments")
		}
		s, err := toString("substr", args[0])
		if err != nil {
			return nil, err
		}
		start, err := toNumber("substr", args[1])
		if err != nil {
			return nil, err
		}
		r := []rune(s)
		if start < 0 {
			start = 0
		}
		if start > len(r) {
			start = len(r)
		}
		end := len(r)
		if len(args) == 3 {
			end, err = toNumber("substr", args[2])
			if err != nil {
				return nil, err
			}
			if end < start {
				end = start
			}
			if end > len(r) {
				end = len(r)
			}
		}
		return Str(string(r[start:end])), nil
	})
	for _, spec := range []struct {
		name  string
		count int
	}{
		{"replace", 1},
		{"replace-all", -1},
	} {
		add(spec.name, replaceBuiltin(spec.name, spec.count))
	}
	add("upper", func(args []Value) (Value, error) {
		if err := lispArgs("upper", args, 1); err != nil {
			return nil, err
		}
		s, err := toString("upper", args[0])
		if err != nil {
			return nil, err
		}
		return Str(strings.ToUpper(s)), nil
	})
	add("lower", func(args []Value) (Value, error) {
		if err := lispArgs("lower", args, 1); err != nil {
			return nil, err
		}
		s, err := toString("lower", args[0])
		if err != nil {
			return nil, err
		}
		return Str(strings.ToLower(s)), nil
	})
	add("trim", func(args []Value) (Value, error) {
		if err := lispArgs("trim", args, 1); err != nil {
			return nil, err
		}
		s, err := toString("trim", args[0])
		if err != nil {
			return nil, err
		}
		return Str(strings.TrimSpace(s)), nil
	})
	add("reverse", func(args []Value) (Value, error) {
		if err := lispArgs("reverse", args, 1); err != nil {
			return nil, err
		}
		s, err := toString("reverse", args[0])
		if err != nil {
			return nil, err
		}
		r := []rune(s)
		for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
			r[i], r[j] = r[j], r[i]
		}
		return Str(string(r)), nil
	})
	add("repeat", func(args []Value) (Value, error) {
		if err := lispArgs("repeat", args, 2); err != nil {
			return nil, err
		}
		s, err := toString("repeat", args[0])
		if err != nil {
			return nil, err
		}
		n, err := toNumber("repeat", args[1])
		if err != nil {
			return nil, err
		}
		if n < 0 {
			n = 0
		}
		return Str(strings.Repeat(s, n)), nil
	})
	add("contains?", func(args []Value) (Value, error) {
		if err := lispArgs("contains?", args, 2); err != nil {
			return nil, err
		}
		s, err := toString("contains?", args[0])
		if err != nil {
			return nil, err
		}
		sub, err := toString("contains?", args[1])
		if err != nil {
			return nil, err
		}
		return Bool(strings.Contains(s, sub)), nil
	})
	add("starts-with?", func(args []Value) (Value, error) {
		if err := lispArgs("starts-with?", args, 2); err != nil {
			return nil, err
		}
		s, err := toString("starts-with?", args[0])
		if err != nil {
			return nil, err
		}
		prefix, err := toString("starts-with?", args[1])
		if err != nil {
			return nil, err
		}
		return Bool(strings.HasPrefix(s, prefix)), nil
	})
	add("ends-with?", func(args []Value) (Value, error) {
		if err := lispArgs("ends-with?", args, 2); err != nil {
			return nil, err
		}
		s, err := toString("ends-with?", args[0])
		if err != nil {
			return nil, err
		}
		suffix, err := toString("ends-with?", args[1])
		if err != nil {
			return nil, err
		}
		return Bool(strings.HasSuffix(s, suffix)), nil
	})
	add("index-of", func(args []Value) (Value, error) {
		if err := lispArgs("index-of", args, 2); err != nil {
			return nil, err
		}
		s, err := toString("index-of", args[0])
		if err != nil {
			return nil, err
		}
		sub, err := toString("index-of", args[1])
		if err != nil {
			return nil, err
		}
		r, sr := []rune(s), []rune(sub)
		for i := 0; i+len(sr) <= len(r); i++ {
			matched := true
			for j := range sr {
				if r[i+j] != sr[j] {
					matched = false
					break
				}
			}
			if matched {
				return Number(i), nil
			}
		}
		return Number(-1), nil
	})
	add("char-at", func(args []Value) (Value, error) {
		if err := lispArgs("char-at", args, 2); err != nil {
			return nil, err
		}
		s, err := toString("char-at", args[0])
		if err != nil {
			return nil, err
		}
		i, err := toNumber("char-at", args[1])
		if err != nil {
			return nil, err
		}
		r := []rune(s)
		if i < 0 || i >= len(r) {
			return nil, fmt.Errorf("char-at: index out of range")
		}
		return Str(string(r[i])), nil
	})
	add("split", func(args []Value) (Value, error) {
		if err := lispArgs("split", args, 2); err != nil {
			return nil, err
		}
		s, err := toString("split", args[0])
		if err != nil {
			return nil, err
		}
		sep, err := toString("split", args[1])
		if err != nil {
			return nil, err
		}
		var parts []string
		if sep == "" {
			for _, r := range s {
				parts = append(parts, string(r))
			}
		} else {
			parts = strings.Split(s, sep)
		}
		out := make(List, len(parts))
		for i, p := range parts {
			out[i] = Str(p)
		}
		return out, nil
	})
	add("join", func(args []Value) (Value, error) {
		if err := lispArgs("join", args, 2); err != nil {
			return nil, err
		}
		list, err := toList("join", args[0])
		if err != nil {
			return nil, err
		}
		sep, err := toString("join", args[1])
		if err != nil {
			return nil, err
		}
		parts := make([]string, len(list))
		for i, v := range list {
			parts[i] = v.String()
		}
		return Str(strings.Join(parts, sep)), nil
	})
	add("string->list", func(args []Value) (Value, error) {
		if err := lispArgs("string->list", args, 1); err != nil {
			return nil, err
		}
		s, err := toString("string->list", args[0])
		if err != nil {
			return nil, err
		}
		out := make(List, 0, len([]rune(s)))
		for _, r := range s {
			out = append(out, Str(string(r)))
		}
		return out, nil
	})
	add("list->string", func(args []Value) (Value, error) {
		if err := lispArgs("list->string", args, 1); err != nil {
			return nil, err
		}
		list, err := toList("list->string", args[0])
		if err != nil {
			return nil, err
		}
		var b strings.Builder
		for _, v := range list {
			b.WriteString(v.String())
		}
		return Str(b.String()), nil
	})

	add("list", func(args []Value) (Value, error) { return List(args), nil })
	add("cons", func(args []Value) (Value, error) {
		if err := lispArgs("cons", args, 2); err != nil {
			return nil, err
		}
		if rest, ok := args[1].(List); ok {
			return append(List{args[0]}, rest...), nil
		}
		return List{args[0], args[1]}, nil
	})
	add("car", func(args []Value) (Value, error) {
		if err := lispArgs("car", args, 1); err != nil {
			return nil, err
		}
		list, err := toList("car", args[0])
		if err != nil {
			return nil, err
		}
		if len(list) == 0 {
			return nilValue, nil
		}
		return list[0], nil
	})
	add("cdr", func(args []Value) (Value, error) {
		if err := lispArgs("cdr", args, 1); err != nil {
			return nil, err
		}
		list, err := toList("cdr", args[0])
		if err != nil {
			return nil, err
		}
		if len(list) == 0 {
			return nilValue, nil
		}
		return List(list[1:]), nil
	})
	add("length", func(args []Value) (Value, error) {
		if err := lispArgs("length", args, 1); err != nil {
			return nil, err
		}
		switch v := args[0].(type) {
		case List:
			return Number(len(v)), nil
		case Str:
			return Number(utf8.RuneCountInString(string(v))), nil
		case Nil:
			return Number(0), nil
		default:
			return nil, fmt.Errorf("length: expected list or string, got %s", v.String())
		}
	})
	add("append", func(args []Value) (Value, error) {
		var out List
		for _, a := range args {
			list, err := toList("append", a)
			if err != nil {
				return nil, err
			}
			out = append(out, list...)
		}
		return out, nil
	})
	add("nth", func(args []Value) (Value, error) {
		if err := lispArgs("nth", args, 2); err != nil {
			return nil, err
		}
		list, err := toList("nth", args[0])
		if err != nil {
			return nil, err
		}
		i, err := toNumber("nth", args[1])
		if err != nil {
			return nil, err
		}
		if i < 0 || i >= len(list) {
			return nilValue, nil
		}
		return list[i], nil
	})

	add("string?", typePredicate("string?", func(v Value) bool { _, ok := v.(Str); return ok }))
	add("number?", typePredicate("number?", func(v Value) bool { _, ok := v.(Number); return ok }))
	add("list?", typePredicate("list?", func(v Value) bool { _, ok := v.(List); return ok }))
	add("symbol?", typePredicate("symbol?", func(v Value) bool { _, ok := v.(Symbol); return ok }))
	add("boolean?", typePredicate("boolean?", func(v Value) bool { _, ok := v.(Bool); return ok }))
	add("function?", typePredicate("function?", func(v Value) bool {
		switch v.(type) {
		case Builtin, Closure:
			return true
		}
		return false
	}))
	add("null?", func(args []Value) (Value, error) {
		if err := lispArgs("null?", args, 1); err != nil {
			return nil, err
		}
		switch v := args[0].(type) {
		case Nil:
			return Bool(true), nil
		case List:
			return Bool(len(v) == 0), nil
		}
		return Bool(false), nil
	})
	add("not", func(args []Value) (Value, error) {
		if err := lispArgs("not", args, 1); err != nil {
			return nil, err
		}
		return Bool(!truthy(args[0])), nil
	})
	add("eq?", func(args []Value) (Value, error) {
		if err := lispArgs("eq?", args, 2); err != nil {
			return nil, err
		}
		a, b := args[0], args[1]
		switch x := a.(type) {
		case Nil:
			_, ok := b.(Nil)
			return Bool(ok), nil
		case Bool:
			y, ok := b.(Bool)
			return Bool(ok && x == y), nil
		case Number:
			y, ok := b.(Number)
			return Bool(ok && x == y), nil
		case Str:
			y, ok := b.(Str)
			return Bool(ok && x == y), nil
		case Symbol:
			y, ok := b.(Symbol)
			return Bool(ok && x == y), nil
		default:
			return Bool(a.String() == b.String()), nil
		}
	})

	add("buffer", func(args []Value) (Value, error) {
		if err := lispArgs("buffer", args, 0); err != nil {
			return nil, err
		}
		return Str(buf.String()), nil
	})
	add("set-buffer!", func(args []Value) (Value, error) {
		if err := lispArgs("set-buffer!", args, 1); err != nil {
			return nil, err
		}
		s, err := toString("set-buffer!", args[0])
		if err != nil {
			return nil, err
		}
		buf.Reset()
		buf.WriteString(s)
		return Str(s), nil
	})
	add("append-buffer!", func(args []Value) (Value, error) {
		if err := lispArgs("append-buffer!", args, 1); err != nil {
			return nil, err
		}
		s, err := toString("append-buffer!", args[0])
		if err != nil {
			return nil, err
		}
		buf.WriteString(s)
		return Str(buf.String()), nil
	})
	add("clear-buffer!", func(args []Value) (Value, error) {
		if err := lispArgs("clear-buffer!", args, 0); err != nil {
			return nil, err
		}
		buf.Reset()
		return nilValue, nil
	})
	add("print", func(args []Value) (Value, error) {
		parts := make([]string, len(args))
		for i, a := range args {
			parts[i] = a.String()
		}
		fmt.Fprintln(out, strings.Join(parts, " "))
		if len(args) == 0 {
			return nilValue, nil
		}
		return args[len(args)-1], nil
	})
	add("pinyin", func(args []Value) (Value, error) {
		if err := lispArgs("pinyin", args, 1); err != nil {
			return nil, err
		}
		s, err := toString("pinyin", args[0])
		if err != nil {
			return nil, err
		}
		pick, ok := pinyinLookup(s)
		if !ok {
			return nilValue, nil
		}
		return Str(pick), nil
	})

	return env
}

func compareBuiltin(name string, cmp func(int, int) bool) func([]Value) (Value, error) {
	return func(args []Value) (Value, error) {
		if err := lispMinArgs(name, args, 2); err != nil {
			return nil, err
		}
		prev, err := toNumber(name, args[0])
		if err != nil {
			return nil, err
		}
		for _, a := range args[1:] {
			cur, err := toNumber(name, a)
			if err != nil {
				return nil, err
			}
			if !cmp(prev, cur) {
				return Bool(false), nil
			}
			prev = cur
		}
		return Bool(true), nil
	}
}

func replaceBuiltin(name string, count int) func([]Value) (Value, error) {
	return func(args []Value) (Value, error) {
		if err := lispArgs(name, args, 3); err != nil {
			return nil, err
		}
		s, err := toString(name, args[0])
		if err != nil {
			return nil, err
		}
		old, err := toString(name, args[1])
		if err != nil {
			return nil, err
		}
		replacement, err := toString(name, args[2])
		if err != nil {
			return nil, err
		}
		return Str(strings.Replace(s, old, replacement, count)), nil
	}
}

func typePredicate(name string, check func(Value) bool) func([]Value) (Value, error) {
	return func(args []Value) (Value, error) {
		if err := lispArgs(name, args, 1); err != nil {
			return nil, err
		}
		return Bool(check(args[0])), nil
	}
}

func EvalLine(env *Env, line string, out io.Writer) error {
	exprs, err := parseAll(line)
	if err != nil {
		return err
	}
	result := nilValue
	for _, expr := range exprs {
		v, err := eval(expr, env)
		if err != nil {
			return err
		}
		result = v
	}
	fmt.Fprintln(out, result.String())
	return nil
}
