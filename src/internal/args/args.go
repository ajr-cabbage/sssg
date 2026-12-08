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

func (p *Parser) Parse(args []string) ([]string, []Flag, error) {
	if len(args) == 0 {
		return []string{}, []Flag{}, nil
	}
	posArgs := []string{}
	flags := []Flag{}
	for _, arg := range args {
		if key, found := strings.CutPrefix(arg, "--"); found {
			if f, ok := p.Flags[key]; ok {
				flags = append(flags, f)
			} else {
				return []string{}, []Flag{}, fmt.Errorf("Invalid Flag: %s", arg)
			}
		} else if bundle, found := strings.CutPrefix(arg, "-"); found {
			fs, err := p.processBundle(bundle)
			if err != nil {
				return []string{}, []Flag{}, fmt.Errorf("Invalid Flag Bundle: %s, %w", arg, err)
			}
			flags = append(flags, fs...)
		} else {
			posArgs = append(posArgs, arg)
		}
	}
	return posArgs, flags, nil
}

func (p *Parser) Bool(name string, defaultValue bool) {
	f := Flag{
		Name:  name,
		Type:  reflect.TypeFor[bool](),
		Value: defaultValue,
	}
	p.Flags[name] = f
	p.Flags[string(name[0])] = f
}

func (p *Parser) Int(name string, defaultValue int) {
	f := Flag{
		Name:  name,
		Type:  reflect.TypeFor[int](),
		Value: defaultValue,
	}
	p.Flags[name] = f
	p.Flags[string(name[0])] = f
}

func (p *Parser) String(name, defaultValue string) {
	f := Flag{
		Name:  name,
		Type:  reflect.TypeFor[string](),
		Value: defaultValue,
	}
	p.Flags[name] = f
	p.Flags[string(name[0])] = f
}

func (p *Parser) Float(name string, defaultValue float32) {
	f := Flag{
		Name:  name,
		Type:  reflect.TypeFor[float32](),
		Value: defaultValue,
	}
	p.Flags[name] = f
	p.Flags[string(name[0])] = f
}

func (p *Parser) processBundle(bundle string) ([]Flag, error) {
	flags := []Flag{}
	if len(bundle) == 0 {
		return []Flag{}, nil
	}
	for _, char := range bundle {
		if f, ok := p.Flags[string(char)]; ok {
			flags = append(flags, f)
		} else {
			return []Flag{}, fmt.Errorf("Invalid flag: %q", char)
		}
	}
	return flags, nil
}
