package tmpl

import (
	"bytes"
	"context"
	"maps"
	"text/template"

	"github.com/Masterminds/sprig/v3"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/xeipuuv/gojsonschema"
)

type IEngine interface {
	ValidateAndRender(ctx context.Context, options RenderOptions) (string, error)
}

// DefaultValues not nil
type RenderOptions struct {
	TemplateContent    string
	SchemaJSON         []byte
	DefaultValues      g.MapStrAny
	UserValuesOverride g.MapStrAny
	PlatformValues     g.MapStrAny
}

type engine struct{}

func NewEngine() IEngine {
	return &engine{}
}

func (e *engine) ValidateAndRender(ctx context.Context, opts RenderOptions) (string, error) {
	// 1. merge Values，Platform > UserOverride > Default
	finalValues := mergeValues(opts.DefaultValues, opts.UserValuesOverride, opts.PlatformValues)

	// 2. verify
	if len(opts.SchemaJSON) > 0 {
		err := validateValues(opts.SchemaJSON, finalValues)
		if err != nil {
			return "", gerror.Wrap(err, "values validation failed against JSON schema")
		}
	}

	// 3. rander
	t, err := template.New("tpl").Funcs(sprig.TxtFuncMap()).Parse(opts.TemplateContent)
	if err != nil {
		return "", gerror.Wrap(err, "failed to parse template")
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, finalValues); err != nil {
		return "", gerror.Wrap(err, "failed to execute template")
	}

	return buf.String(), nil
}

func mergeValues(defaults, overrides, platform g.MapStrAny) g.MapStrAny {
	merged := make(g.MapStrAny)
	maps.Copy(merged, defaults)
	maps.Copy(merged, overrides)
	maps.Copy(merged, platform)
	return merged
}

func validateValues(schemaJSON []byte, values g.MapStrAny) error {
	schemaLoader := gojsonschema.NewBytesLoader(schemaJSON)
	documentLoader := gojsonschema.NewGoLoader(values)

	result, err := gojsonschema.Validate(schemaLoader, documentLoader)
	if err != nil {
		return gerror.Wrap(err, "error during JSON schema validation")
	}

	if !result.Valid() {
		var errs []string
		for _, desc := range result.Errors() {
			errs = append(errs, desc.String())
		}
		return gerror.Newf("invalid parameters: %v", errs)
	}

	return nil
}
