package args

import (
	"fmt"
	"reflect"
	"strconv"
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

func (p *Parser) Parse(args []string) ([]string, error) {
	if len(args) == 0 {
		return []string{}, nil
	}
	positionalArgs := []string{}
	for i := 0; i < len(args); i++ {
		if tag, found := strings.CutPrefix(args[i], "--"); found {
			err := p.processLongFlag(tag)
			if err != nil {
				return []string{}, err
			}
		} else if tag, found := strings.CutPrefix(args[i], "-"); found {
			switch len(tag) {
			case 0:
				return []string{}, fmt.Errorf("Invalid short flag: %s", args[i])
			case 1:
				consumeArg, err := p.processShortFlag(tag, args[i+1])
				if err != nil {
					return []string{}, fmt.Errorf("Error processing short flag '%s': %w", args[i], err)
				}
				if consumeArg {
					i += 1
				}
			default:
				err := p.processBundle(args[i])
				if err != nil {
					return []string{}, fmt.Errorf("Error processing bundle '%s': %w", args[i], err)
				}
			}
		} else {
			positionalArgs = append(positionalArgs, args[i])
		}
	}
	return positionalArgs, nil
}

func (p *Parser) GetValue(name string) (any, error) {
	f, ok := p.Flags[name]
	if !ok {
		return nil, fmt.Errorf("Invalid flag: %s", name)
	}
	return f.Value, nil
}

func (p *Parser) Bool(name string, defaultValue bool) {
	f := Flag{
		Name:  name,
		Type:  reflect.TypeFor[bool](),
		Value: defaultValue,
	}
	p.Flags[name] = f
	//p.Flags[string(name[0])] = f
}

func (p *Parser) Int(name string, defaultValue int) {
	f := Flag{
		Name:  name,
		Type:  reflect.TypeFor[int](),
		Value: defaultValue,
	}
	p.Flags[name] = f
	//p.Flags[string(name[0])] = f
}

func (p *Parser) String(name, defaultValue string) {
	f := Flag{
		Name:  name,
		Type:  reflect.TypeFor[string](),
		Value: defaultValue,
	}
	p.Flags[name] = f
	//p.Flags[string(name[0])] = f
}

func (p *Parser) Float(name string, defaultValue float64) {
	f := Flag{
		Name:  name,
		Type:  reflect.TypeFor[float64](),
		Value: defaultValue,
	}
	p.Flags[name] = f
	//p.Flags[string(name[0])] = f
}

func (p *Parser) processLongFlag(tag string) error {
	if strings.Contains(tag, "=") {
		tokens := strings.SplitN(tag, "=", 2)
		key := tokens[0]
		f, ok := p.Flags[key]
		if !ok {
			return fmt.Errorf("Invalid flag: %s", tag)
		}
		switch f.Type {
		case reflect.TypeFor[bool]():
			if len(tokens) == 1 {
				f.Value = true
				p.Flags[key] = f
			} else {
				val, err := strconv.ParseBool(tokens[1])
				if err != nil {
					return fmt.Errorf("Error parsing bool flag: %s", tag)
				}
				f.Value = val
				p.Flags[key] = f
			}
		case reflect.TypeFor[int]():
			if len(tokens) == 1 {
				return fmt.Errorf("No value passed for flag: %s", tag)
			} else {
				val, err := strconv.ParseInt(tokens[1], 10, 32)
				if err != nil {
					return fmt.Errorf("Error parsing int flag: %s", tag)
				}
				f.Value = int(val)
				p.Flags[key] = f
			}
		case reflect.TypeFor[float64]():
			if len(tokens) == 1 {
				return fmt.Errorf("No value passed for flag: %s", tag)
			} else {
				val, err := strconv.ParseFloat(tokens[1], 64)
				if err != nil {
					return fmt.Errorf("Error parsing float flag: %s", tag)
				}
				f.Value = float32(val)
				p.Flags[key] = f
			}
		case reflect.TypeFor[string]():
			if len(tokens) == 1 {
				return fmt.Errorf("No value passed for flag: %s", tag)
			} else {
				trimmed := strings.TrimPrefix(tokens[1], `"`)
				trimmed = strings.TrimSuffix(trimmed, `"`)
			}
		default:
			return fmt.Errorf("Invalid type: %v", f.Type)
		}
	} else {
		f, ok := p.Flags[tag]
		if !ok {
			return fmt.Errorf("Invalid flag: %s", tag)
		}
		if f.Type != reflect.TypeFor[bool]() {
			return fmt.Errorf("No value assignment found for flag: %s", tag)
		}
		f.Value = true
		p.Flags[tag] = f
	}
	return nil
}

func (p *Parser) processShortFlag(tag, nextArg string) (bool, error) {
	return true, nil
}

func (p *Parser) processBundle(bundle string) error {
	return nil
}
