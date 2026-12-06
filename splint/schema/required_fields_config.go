package schema

type RequiredFieldsConfig struct {
	Fields map[string][]string
}

func NewDefaultConfig() *RequiredFieldsConfig {
	return &RequiredFieldsConfig{
		Fields: map[string][]string{},
	}
}
