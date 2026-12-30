package notify

import (
	"strings"
	"testing"
)

func TestTemplateRenderer(t *testing.T) {
	renderer, err := NewTemplateRenderer()
	if err != nil {
		t.Fatal(err)
	}

	data := map[string]any{
		"OrderID": "order-123",
		"Area":    "Bole",
		"Total":   522.50,
	}

	content, err := renderer.Render(data)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(content.Subject, "Addis Eats") {
		t.Error("subject does not contain Addis Eats")
	}

	if !strings.Contains(content.Text, "order-123") {
		t.Error("text email does not contain order ID")
	}

	if !strings.Contains(content.HTML, "order-123") {
		t.Error("HTML email does not contain order ID")
	}

	if !strings.Contains(content.HTML, "እናመሰግናለን") {
		t.Error("HTML email does not contain Amharic text")
	}
}

func TestTemplateRendererHTMLEscaping(t *testing.T) {
	renderer, err := NewTemplateRenderer()
	if err != nil {
		t.Fatal(err)
	}

	content, err := renderer.Render(map[string]any{
		"OrderID": "<script>alert('test')</script>",
		"Area":    "Bole",
		"Total":   100,
	})
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(content.HTML, "<script>") {
		t.Error("HTML template did not escape script content")
	}

	if !strings.Contains(content.HTML, "&lt;script&gt;") {
		t.Error("HTML template did not produce escaped content")
	}
}
