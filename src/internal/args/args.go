package args

import (
	"fmt"
	"reflect"
	"strings"
)

type Flag struct {
	Name  string
	Type  reflect.Type
	Value any
}

type Parser struct {
	Flags map[string]Flag
}

func NewParser() *Parser {
	p := Parser{}
	p.Flags = make(map[string]Flag)
	return &p
}

func (p *Parser) Parse(args []string) error {
	if len(args) == 0 {
		return nil
	}
	for _, arg := range args {
		var key string
		if strings.HasPrefix(arg, "--") {
			key = strings.TrimPrefix(arg, "--")
		} else if strings.HasPrefix(arg, "-") {
			key = strings.TrimPrefix(arg, "-")
		} else {
			return fmt.Errorf("Invalid Flag: %s", arg)
		}
		f, ok := p.Flags[key]
		if !ok {
			return fmt.Errorf("Invalid Flag: %s", arg)
		}
		switch f.Type {
		case reflect.TypeFor[bool]():
		case reflect.TypeFor[int]():
		case reflect.TypeFor[string]():
		case reflect.TypeFor[float32]():
		default:
			return fmt.Errorf("Invalid Type: %v", f.Type)
		}
	}
}

func (p *Parser) Bool(name string, defaultValue bool) {
	f := Flag{
		Name:  name,
		Type:  reflect.TypeFor[bool](),
		Value: defaultValue,
	}
	p.Flags[name] = f
}

func (p *Parser) Int(name string, defaultValue int) {
	f := Flag{
		Name:  name,
		Type:  reflect.TypeFor[int](),
		Value: defaultValue,
	}
	p.Flags[name] = f
}

func (p *Parser) String(name, defaultValue string) {
	f := Flag{
		Name:  name,
		Type:  reflect.TypeFor[string](),
		Value: defaultValue,
	}
	p.Flags[name] = f
}

func (p *Parser) Float(name string, defaultValue float32) {
	f := Flag{
		Name:  name,
		Type:  reflect.TypeFor[float32](),
		Value: defaultValue,
	}
	p.Flags[name] = f
}
