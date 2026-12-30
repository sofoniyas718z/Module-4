package notify

import (
	"bytes"
	"context"
	"fmt"
	"mime"
	"mime/multipart"
	"net/mail"
	"net/smtp"
	"net/textproto"
)

type SMTPNotifier struct {
	Addr     string
	From     string
	Renderer *TemplateRenderer
}

func (s SMTPNotifier) Send(ctx context.Context, n Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if n.To.Email == "" {
		return fmt.Errorf("recipient email is required")
	}

	content, err := s.Renderer.Render(n.Data)
	if err != nil {
		return err
	}

	from, err := mail.ParseAddress(s.From)
	if err != nil {
		return err
	}

	to, err := mail.ParseAddress(n.To.Email)
	if err != nil {
		return err
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	var message bytes.Buffer

	fmt.Fprintf(&message, "From: %s\r\n", from.String())
	fmt.Fprintf(&message, "To: %s\r\n", to.String())
	fmt.Fprintf(&message, "Subject: %s\r\n", mime.QEncoding.Encode("UTF-8", content.Subject))
	fmt.Fprint(&message, "MIME-Version: 1.0\r\n")
	fmt.Fprintf(&message, "Content-Type: multipart/alternative; boundary=%s\r\n", writer.Boundary())
	fmt.Fprint(&message, "\r\n")

	textHeader := make(textproto.MIMEHeader)
	textHeader.Set("Content-Type", "text/plain; charset=UTF-8")
	textHeader.Set("Content-Transfer-Encoding", "8bit")

	textPart, err := writer.CreatePart(textHeader)
	if err != nil {
		return err
	}

	if _, err := textPart.Write([]byte(content.Text)); err != nil {
		return err
	}

	htmlHeader := make(textproto.MIMEHeader)
	htmlHeader.Set("Content-Type", "text/html; charset=UTF-8")
	htmlHeader.Set("Content-Transfer-Encoding", "8bit")

	htmlPart, err := writer.CreatePart(htmlHeader)
	if err != nil {
		return err
	}

	if _, err := htmlPart.Write([]byte(content.HTML)); err != nil {
		return err
	}

	if err := writer.Close(); err != nil {
		return err
	}

	message.Write(body.Bytes())

	return smtp.SendMail(
		s.Addr,
		nil,
		from.Address,
		[]string{to.Address},
		message.Bytes(),
	)
}
