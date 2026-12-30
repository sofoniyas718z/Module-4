package notify

import (
	"bytes"
	"embed"
	htmltemplate "html/template"
	texttemplate "text/template"
)

//go:embed templates/*.tmpl
var templateFiles embed.FS

type EmailContent struct {
	Subject string
	Text    string
	HTML    string
}

type TemplateRenderer struct {
	subject *texttemplate.Template
	text    *texttemplate.Template
	html    *htmltemplate.Template
}

func NewTemplateRenderer() (*TemplateRenderer, error) {
	subject, err := texttemplate.ParseFS(
		templateFiles,
		"templates/order_confirmed.subject.tmpl",
	)
	if err != nil {
		return nil, err
	}

	text, err := texttemplate.ParseFS(
		templateFiles,
		"templates/order_confirmed.txt.tmpl",
	)
	if err != nil {
		return nil, err
	}

	html, err := htmltemplate.ParseFS(
		templateFiles,
		"templates/order_confirmed.html.tmpl",
	)
	if err != nil {
		return nil, err
	}

	return &TemplateRenderer{
		subject: subject,
		text:    text,
		html:    html,
	}, nil
}

func (r *TemplateRenderer) Render(data map[string]any) (EmailContent, error) {
	var content EmailContent
	var subjectBuf, textBuf, htmlBuf bytes.Buffer

	if err := r.subject.Execute(&subjectBuf, data); err != nil {
		return content, err
	}

	if err := r.text.Execute(&textBuf, data); err != nil {
		return content, err
	}

	if err := r.html.Execute(&htmlBuf, data); err != nil {
		return content, err
	}

	content.Subject = subjectBuf.String()
	content.Text = textBuf.String()
	content.HTML = htmlBuf.String()

	return content, nil
}
