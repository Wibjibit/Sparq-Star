package schema

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

// Tag is the parsed `sparq:"…"` struct tag.
type Tag struct {
	Mode     string
	Label    string
	Help     string
	Widget   Widget
	Min      *float64
	Max      *float64
	Enum     []string
	Pattern  string
	Shared   string
	Unit     string
	Required bool
	Secret   bool
}

// secretNameRe matches Go field names that should be auto-flagged as secrets.
var secretNameRe = regexp.MustCompile(`(?i)(password|psk|apikey|authkey|secret)`)

// ParseSparqTag parses the contents of the `sparq:"…"` tag into a Tag.
// The first comma-separated token is the mode ("simple" or "advanced");
// subsequent tokens are key=value pairs. Values may contain commas if
// wrapped in single quotes.
func ParseSparqTag(tag string) (Tag, error) {
	out := Tag{Mode: ModeAdvanced}
	if tag == "" {
		return out, nil
	}

	tokens, err := splitSparqTag(tag)
	if err != nil {
		return out, err
	}

	first := tokens[0]
	rest := tokens[1:]
	switch first {
	case ModeSimple, ModeAdvanced:
		out.Mode = first
	default:
		if !strings.Contains(first, "=") {
			return out, fmt.Errorf("schema: unknown mode %q (want simple or advanced)", first)
		}
		rest = tokens
	}

	for _, tok := range rest {
		if tok == "" {
			continue
		}
		eq := strings.IndexByte(tok, '=')
		if eq <= 0 {
			return out, fmt.Errorf("schema: malformed tag token %q (want key=value)", tok)
		}
		key := strings.TrimSpace(tok[:eq])
		val := tok[eq+1:]
		if len(val) >= 2 && val[0] == '\'' && val[len(val)-1] == '\'' {
			val = val[1 : len(val)-1]
		}

		switch key {
		case KeyLabel:
			out.Label = val
		case KeyHelp:
			out.Help = val
		case KeyWidget:
			out.Widget = Widget(val)
		case KeyMin:
			f, err := strconv.ParseFloat(val, 64)
			if err != nil {
				return out, fmt.Errorf("schema: min=%q not numeric: %w", val, err)
			}
			out.Min = &f
		case KeyMax:
			f, err := strconv.ParseFloat(val, 64)
			if err != nil {
				return out, fmt.Errorf("schema: max=%q not numeric: %w", val, err)
			}
			out.Max = &f
		case KeyEnum:
			parts := strings.Split(val, "|")
			out.Enum = make([]string, 0, len(parts))
			for _, p := range parts {
				if p = strings.TrimSpace(p); p != "" {
					out.Enum = append(out.Enum, p)
				}
			}
		case KeyPattern:
			out.Pattern = val
		case KeyShared:
			out.Shared = val
		case KeyUnit:
			out.Unit = val
		case KeyRequired:
			out.Required = parseBool(val)
		case KeySecret:
			out.Secret = parseBool(val)
		default:
			return out, fmt.Errorf("schema: unknown tag key %q", key)
		}
	}

	return out, nil
}

func parseBool(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "y":
		return true
	}
	return false
}

// splitSparqTag splits on commas, honoring single-quoted runs so that a
// value like `label='Hello, world'` stays one token.
func splitSparqTag(tag string) ([]string, error) {
	var (
		out    []string
		cur    strings.Builder
		inQuot bool
	)
	for i := 0; i < len(tag); i++ {
		c := tag[i]
		switch c {
		case '\'':
			inQuot = !inQuot
			cur.WriteByte(c)
		case ',':
			if inQuot {
				cur.WriteByte(c)
			} else {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteByte(c)
		}
	}
	if inQuot {
		return nil, errors.New("schema: unterminated single-quoted value")
	}
	out = append(out, cur.String())
	return out, nil
}

// DescribeStruct walks v (which must be a struct or pointer-to-struct) and
// returns a slice of SectionDescriptor grouped by the INI section. Fields
// without an `ini:"Section.Key"` tag are skipped.
func DescribeStruct(v any) ([]SectionDescriptor, error) {
	if v == nil {
		return nil, errors.New("schema: DescribeStruct: nil value")
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil, fmt.Errorf("schema: DescribeStruct: want struct, got %s", rv.Kind())
	}
	rt := rv.Type()

	sectionIdx := map[string]int{}
	var sections []SectionDescriptor

	for i := 0; i < rt.NumField(); i++ {
		sf := rt.Field(i)
		if !sf.IsExported() {
			continue
		}
		iniTag := sf.Tag.Get(TagINI)
		if iniTag == "" {
			continue
		}
		dot := strings.IndexByte(iniTag, '.')
		if dot <= 0 || dot == len(iniTag)-1 {
			return nil, fmt.Errorf("schema: field %s: malformed ini tag %q", sf.Name, iniTag)
		}
		section := iniTag[:dot]
		iniKey := iniTag[dot+1:]

		tag, err := ParseSparqTag(sf.Tag.Get(TagSparq))
		if err != nil {
			return nil, fmt.Errorf("schema: field %s: %w", sf.Name, err)
		}

		ft := inferFieldType(sf.Type, tag.Enum)
		widget := tag.Widget
		if widget == "" {
			widget = inferWidget(ft, tag.Enum)
		}

		label := tag.Label
		if label == "" {
			label = sf.Name
		}

		secret := tag.Secret
		if !secret && secretNameRe.MatchString(sf.Name) {
			secret = true
		}
		if secret && widget == "" {
			widget = WidgetSecret
		}

		fd := FieldDescriptor{
			Name:     snakeCase(sf.Name),
			INIKey:   iniKey,
			Section:  section,
			Label:    label,
			Type:     ft,
			Widget:   widget,
			Help:     tag.Help,
			Pattern:  tag.Pattern,
			Min:      tag.Min,
			Max:      tag.Max,
			Enum:     tag.Enum,
			Unit:     tag.Unit,
			Shared:   tag.Shared,
			Simple:   tag.Mode == ModeSimple,
			Required: tag.Required,
			Secret:   secret,
		}

		idx, ok := sectionIdx[section]
		if !ok {
			sections = append(sections, SectionDescriptor{Name: section, Label: section})
			idx = len(sections) - 1
			sectionIdx[section] = idx
		}
		sections[idx].Fields = append(sections[idx].Fields, fd)
	}

	return sections, nil
}

func inferFieldType(t reflect.Type, enum []string) FieldType {
	if len(enum) > 0 {
		return TypeEnum
	}
	switch t.Kind() {
	case reflect.Bool:
		return TypeBool
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return TypeInt
	case reflect.Float32, reflect.Float64:
		return TypeFloat
	default:
		return TypeString
	}
}

func inferWidget(ft FieldType, enum []string) Widget {
	if len(enum) > 0 {
		return WidgetSelect
	}
	switch ft {
	case TypeBool:
		return WidgetToggle
	case TypeInt, TypeFloat:
		return WidgetNumber
	case TypeEnum:
		return WidgetSelect
	default:
		return WidgetText
	}
}

// snakeCase converts a Go CamelCase identifier to lowercase snake_case.
func snakeCase(s string) string {
	var b strings.Builder
	for i, r := range s {
		if i > 0 && isUpper(r) {
			prev := rune(s[i-1])
			if !isUpper(prev) || (i+1 < len(s) && !isUpper(rune(s[i+1]))) {
				b.WriteByte('_')
			}
		}
		if isUpper(r) {
			b.WriteRune(r + 32)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isUpper(r rune) bool { return r >= 'A' && r <= 'Z' }
