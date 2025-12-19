package internal

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

type ServiceGenerator struct {
	serviceName string
}

func NewServiceGenerator(serviceName string) *ServiceGenerator {
	return &ServiceGenerator{serviceName: serviceName}
}

// ToPascalCase converts "master-data" to "MasterData"
func (sg *ServiceGenerator) ToPascalCase(s string) string {
	return sg.toCase(s, true, false)
}

// ToCamelCase converts "master-data" to "masterData"
func (sg *ServiceGenerator) ToCamelCase(s string) string {
	return sg.toCase(s, false, false)
}

// ToSnakeCase converts "master-data" to "master_data"
func (sg *ServiceGenerator) ToSnakeCase(s string) string {
	return sg.toCase(s, false, true)
}

// GetKebabName returns "master-data"
func (sg *ServiceGenerator) GetKebabName() string {
	return strings.ToLower(strings.ReplaceAll(sg.serviceName, "_", "-"))
}

// GetSnakeName returns "master_data"
func (sg *ServiceGenerator) GetSnakeName() string {
	return sg.ToSnakeCase(sg.serviceName)
}

// GetPascalName returns "MasterData"
func (sg *ServiceGenerator) GetPascalName() string {
	return sg.ToPascalCase(sg.serviceName)
}

// GetCamelName returns "masterData"
func (sg *ServiceGenerator) GetCamelName() string {
	return sg.ToCamelCase(sg.serviceName)
}

func (sg *ServiceGenerator) toCase(s string, pascal bool, snake bool) string {
	// Clean the string
	s = strings.ReplaceAll(s, "-", " ")
	s = strings.ReplaceAll(s, "_", " ")

	var result strings.Builder
	var nextUpper = pascal

	for i, r := range s {
		if r == ' ' {
			if snake {
				result.WriteRune('_')
			}
			nextUpper = true
			continue
		}

		if snake {
			if i > 0 && unicode.IsUpper(r) {
				result.WriteRune('_')
			}
			result.WriteRune(unicode.ToLower(r))
		} else {
			if nextUpper {
				result.WriteRune(unicode.ToUpper(r))
				nextUpper = false
			} else {
				result.WriteRune(unicode.ToLower(r))
			}
		}
	}

	return result.String()
}

func (sg *ServiceGenerator) GetTimestamp() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

// ServiceData holds data for templates
type ServiceData struct {
	ServiceName string
	PascalName  string
	CamelName   string
	KebabName   string
	SnakeName   string
	ModulePath  string
	Timestamp   string
}

// ParseField parses field string like "name:string"
func ParseField(fieldStr string) (Field, error) {
	parts := strings.Split(fieldStr, ":")
	if len(parts) != 2 {
		return Field{}, fmt.Errorf("invalid field format: %s", fieldStr)
	}

	return Field{
		Name: strings.Title(parts[0]),
		Type: parts[1],
		Tag:  generateFieldTag(parts[0], parts[1]),
	}, nil
}

type Field struct {
	Name string
	Type string
	Tag  string
}

func generateFieldTag(name, fieldType string) string {
	return "`json:\"" + strings.ToLower(name) + "\"`"
}
