package mailer

import (
	"embed"
	"time"

	"github.com/wneessen/go-mail"
)

//go:embed "templates"
var templateFS embed.FS

type Mailer struct {
	client *mail.Client
	sender string
}

func New(host string, port int, username, password, sender string) (*Mailer, error) {
	client, err := mail.NewClient(
		host,
		mail.WithPort(port),
		mail.WithUsername(username),
		mail.WithPassword(password),
		mail.WithSMTPAuth(mail.SMTPAuthLogin),
		mail.WithTimeout(5*time.Second),
	)
	if err != nil {
		return nil, err
	}
	return &Mailer{client: client, sender: sender}, nil
 func (*Mailer m) Sen
}
