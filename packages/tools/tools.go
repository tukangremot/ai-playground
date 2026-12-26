package tools

import (
	"fmt"
	"reflect"
	"strings"
)

// CapabilitySpec describes a capability's name, HTTP/access method, description, tags, and its input/output structures.
type CapabilitySpec struct {
	Name        string
	Method      string
	Description string
	Tags        []string
	Input       any
	Output      any
}

// Tools is the interface implemented by all tool integrations.
type Tools interface {
	Name() string
	Describe() []CapabilitySpec
	FormatList() string
}

// FormatToolsList formats a slice of tools into a single bulleted list string.
func FormatToolsList(items []Tools) string {
	var b strings.Builder
	for i, t := range items {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(t.FormatList())
	}
	return b.String()
}

// FormatToolList formats a tool and its capabilities as a readable bulleted list.
func FormatToolList(t Tools) string {
	var b strings.Builder
	fmt.Fprintf(&b, "- Tool: %s\n", t.Name())
	for _, cap := range t.Describe() {
		if cap.Method != "" {
			fmt.Fprintf(&b, "  - Capability: %s (%s)\n", cap.Name, cap.Method)
		} else {
			fmt.Fprintf(&b, "  - Capability: %s\n", cap.Name)
		}
		b.WriteString("    Input:\n")
		writeTypeFields(&b, reflect.TypeOf(cap.Input), "      ")
		b.WriteString("    Output:\n")
		writeTypeFields(&b, reflect.TypeOf(cap.Output), "      ")
	}
	return strings.TrimRight(b.String(), "\n")
}

func writeTypeFields(b *strings.Builder, t reflect.Type, indent string) {
	if t == nil {
		return
	}
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		fmt.Fprintf(b, "%s- (%s)\n", indent, t.String())
		return
	}

	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name := jsonFieldName(f)
		ft := f.Type
		for ft.Kind() == reflect.Ptr {
			ft = ft.Elem()
		}

		switch ft.Kind() {
		case reflect.Struct:
			fmt.Fprintf(b, "%s- %s (object):\n", indent, name)
			writeTypeFields(b, ft, indent+"  ")
		case reflect.Slice:
			elem := ft.Elem()
			for elem.Kind() == reflect.Ptr {
				elem = elem.Elem()
			}
			if elem.Kind() == reflect.Struct {
				fmt.Fprintf(b, "%s- %s ([]object):\n", indent, name)
				writeTypeFields(b, elem, indent+"  ")
			} else {
				fmt.Fprintf(b, "%s- %s ([]%s)\n", indent, name, elem.String())
			}
		default:
			fmt.Fprintf(b, "%s- %s (%s)\n", indent, name, ft.String())
		}
	}
}

func jsonFieldName(f reflect.StructField) string {
	tag := f.Tag.Get("json")
	if tag == "" {
		return f.Name
	}
	name, _, _ := strings.Cut(tag, ",")
	if name == "" || name == "-" {
		return f.Name
	}
	return name
}
