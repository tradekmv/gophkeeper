// Package presenter provides UI helpers for CLI and TUI.
package presenter

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/tradekmv/gophkeeper.git/internal/model"
)

// Printer interface for output formatting.
type Printer interface {
	PrintSecrets(secrets []model.SecretResponse)
	PrintSecret(secret *model.SecretResponse)
}

// Prompter interface for user input.
type Prompter interface {
	PromptData(secretType string) string
}

// Writer interface for output operations
type Writer interface {
	Print(a ...any)
	Printf(format string, a ...any)
	Println(a ...any)
}

// defaultWriter implements Writer using fmt
type defaultWriter struct{}

func (d *defaultWriter) Print(a ...any)                 { fmt.Print(a...) }
func (d *defaultWriter) Printf(format string, a ...any) { fmt.Printf(format, a...) }
func (d *defaultWriter) Println(a ...any)               { fmt.Println(a...) }

// nulldevWriter discards all output
type nulldevWriter struct{}

func (n *nulldevWriter) Print(a ...any)                 {}
func (n *nulldevWriter) Printf(format string, a ...any) {}
func (n *nulldevWriter) Println(a ...any)               {}

// NullDevWriter returns a writer that discards all output
func NullDevWriter() Writer {
	return &nulldevWriter{}
}

// CLIOutput formats output for command-line interface.
type CLIOutput struct {
	w Writer
}

// NewCLIOutput creates a CLIOutput that writes to the given Writer.
func NewCLIOutput(w Writer) *CLIOutput {
	if w == nil {
		w = &defaultWriter{}
	}
	return &CLIOutput{w: w}
}

// PrintSecrets prints a table of secrets to stdout.
func (c *CLIOutput) PrintSecrets(secrets []model.SecretResponse) {
	w := c.w
	if len(secrets) == 0 {
		w.Println("No secrets found")
		return
	}

	w.Printf("%-36s %-10s %s\n", "ID", "TYPE", "METADATA")
	w.Println(strings.Repeat("-", 80))

	for _, s := range secrets {
		w.Printf("%-36s %-10s %s\n", s.ID.String(), secretTypeName(s.Type), s.Metadata)
	}
}

// secretTypeName returns human-readable type name.
func secretTypeName(t model.SecretType) string {
	switch t {
	case model.TypeLogin:
		return "login"
	case model.TypeNote:
		return "note"
	case model.TypeCard:
		return "card"
	case model.TypeFile:
		return "file"
	case model.TypeOTP:
		return "otp"
	default:
		return string(t)
	}
}

// PrintSecret prints a single secret in detail to stdout.
func (c *CLIOutput) PrintSecret(secret *model.SecretResponse) {
	w := c.w
	w.Printf("ID:       %s\n", secret.ID)
	w.Printf("Type:     %s\n", secretTypeName(secret.Type))
	w.Printf("Metadata: %s\n", secret.Metadata)

	if secret.Data != "" {
		var data map[string]any
		if err := json.Unmarshal([]byte(secret.Data), &data); err == nil {
			w.Println("Data:")
			for k, v := range data {
				// Mask sensitive fields
				if k == "password" || k == "cvv" || k == "secret" {
					w.Printf("  %s: %s\n", k, "***")
				} else {
					w.Printf("  %s: %v\n", k, v)
				}
			}
		} else {
			w.Printf("Data: %s\n", secret.Data)
		}
	}
}

// Reader interface for testing
type Reader interface {
	ReadString(delim byte) (string, error)
}

// PromptData prompts for secret data based on type
func PromptData(secretType string, r Reader) string {
	return PromptDataWithWriter(secretType, r, &defaultWriter{})
}

// PromptDataWithWriter prompts for secret data with a custom writer.
func PromptDataWithWriter(secretType string, r Reader, w Writer) string {
	reader, ok := r.(*bufio.Reader)
	if !ok {
		reader = bufio.NewReader(os.Stdin)
	}

	switch secretType {
	case "login", "login_secret":
		return promptLogin(reader, w)
	case "note", "note_secret":
		return promptNote(reader, w)
	case "card", "card_secret":
		return promptCard(reader, w)
	case "otp", "otp_secret":
		return promptOTP(reader, w)
	case "file", "file_secret":
		return promptFile(reader, w)
	default:
		return promptNote(reader, w)
	}
}

func promptLogin(reader *bufio.Reader, w Writer) string {
	w.Print("Login: ")
	login, _ := reader.ReadString('\n')
	w.Print("Password: ")
	password, _ := reader.ReadString('\n')
	w.Print("URL (optional): ")
	url, _ := reader.ReadString('\n')
	data, _ := json.Marshal(map[string]any{
		"login":    strings.TrimSpace(login),
		"password": strings.TrimSpace(password),
		"url":      strings.TrimSpace(url),
	})
	return string(data)
}

func promptNote(reader *bufio.Reader, w Writer) string {
	w.Println("Content (Ctrl+D to finish):")
	var content strings.Builder
	io.Copy(&content, reader)
	data, _ := json.Marshal(map[string]any{
		"content": content.String(),
	})
	return string(data)
}

func promptCard(reader *bufio.Reader, w Writer) string {
	w.Print("Card number: ")
	number, _ := reader.ReadString('\n')
	w.Print("Holder name: ")
	holder, _ := reader.ReadString('\n')
	w.Print("Expiry (MM/YY): ")
	expiry, _ := reader.ReadString('\n')
	w.Print("CVV: ")
	cvv, _ := reader.ReadString('\n')

	parts := strings.Split(strings.TrimSpace(expiry), "/")
	mm, yy := "", ""
	if len(parts) == 2 {
		mm, yy = parts[0], parts[1]
	}
	data, _ := json.Marshal(map[string]any{
		"number":      strings.TrimSpace(number),
		"holder_name": strings.TrimSpace(holder),
		"expiry_mm":   mm,
		"expiry_yy":   yy,
		"cvv":         strings.TrimSpace(cvv),
	})
	return string(data)
}

func promptOTP(reader *bufio.Reader, w Writer) string {
	w.Print("Secret: ")
	secret, _ := reader.ReadString('\n')
	w.Print("Issuer (optional): ")
	issuer, _ := reader.ReadString('\n')
	w.Print("Account (optional): ")
	account, _ := reader.ReadString('\n')
	data, _ := json.Marshal(map[string]any{
		"secret":  strings.TrimSpace(secret),
		"type":    "totp",
		"digits":  6,
		"period":  30,
		"issuer":  strings.TrimSpace(issuer),
		"account": strings.TrimSpace(account),
	})
	return string(data)
}

func promptFile(reader *bufio.Reader, w Writer) string {
	w.Print("Filename: ")
	filename, _ := reader.ReadString('\n')
	filename = strings.TrimSpace(filename)
	if filename == "" {
		w.Println("Filename is required")
		return ""
	}

	w.Print("MIME type (or Enter for application/octet-stream): ")
	mime, _ := reader.ReadString('\n')
	mime = strings.TrimSpace(mime)
	if mime == "" {
		mime = "application/octet-stream"
	}

	w.Print("File path: ")
	path, _ := reader.ReadString('\n')
	path = strings.TrimSpace(path)
	if path == "" {
		w.Println("File path is required")
		return ""
	}

	data, err := os.ReadFile(path)
	if err != nil {
		w.Printf("Error reading file: %v\n", err)
		return ""
	}

	dataB64 := base64.StdEncoding.EncodeToString(data)
	dataMap := map[string]any{
		"filename": filename,
		"mime":     mime,
		"size":     len(data),
		"content":  dataB64,
	}
	result, _ := json.Marshal(dataMap)
	return string(result)
}

// TUIOutput formats output for terminal user interface.
type TUIOutput struct {
	w Writer
}

// NewTUIOutput creates a TUIOutput that writes to the given Writer.
func NewTUIOutput(w Writer) *TUIOutput {
	if w == nil {
		w = &defaultWriter{}
	}
	return &TUIOutput{w: w}
}

// PrintSecrets prints a numbered list of secrets for TUI.
func (t *TUIOutput) PrintSecrets(secrets []model.SecretResponse) {
	w := t.w
	if len(secrets) == 0 {
		w.Println("No secrets yet.")
		return
	}
	for i, s := range secrets {
		w.Printf("%d. [%s] %s\n", i+1, secretTypeName(s.Type), s.Metadata)
	}
}

// PrintSecret prints secret details formatted for TUI.
func (t *TUIOutput) PrintSecret(secret *model.SecretResponse) {
	w := t.w
	w.Println("\n=== Secret Details ===")
	w.Printf("ID:       %s\n", secret.ID)
	w.Printf("Type:     %s\n", secretTypeName(secret.Type))
	w.Printf("Metadata: %s\n", secret.Metadata)

	if secret.Data != "" {
		w.Println("\nData:")
		var data map[string]any
		if err := json.Unmarshal([]byte(secret.Data), &data); err == nil {
			for k, v := range data {
				if k == "password" || k == "cvv" || k == "secret" {
					w.Printf("  %s: %s\n", k, "***")
				} else {
					w.Printf("  %s: %v\n", k, v)
				}
			}
		} else {
			w.Printf("  %s\n", secret.Data)
		}
	}
}

// TUIPrompter provides interactive prompting for TUI with custom reader.
type TUIPrompter struct {
	reader *bufio.Reader
	w      Writer
}

// NewTUIPrompter creates a new TUIPrompter with the given reader.
func NewTUIPrompter(reader *bufio.Reader) *TUIPrompter {
	return &TUIPrompter{reader: reader, w: &defaultWriter{}}
}

// NewTUIPrompterWithWriter creates a TUIPrompter with a custom writer for prompts.
func NewTUIPrompterWithWriter(reader *bufio.Reader, w Writer) *TUIPrompter {
	if w == nil {
		w = &defaultWriter{}
	}
	return &TUIPrompter{reader: reader, w: w}
}

// PromptField prompts the user with a label and returns the input.
func (t *TUIPrompter) PromptField(label string) (string, error) {
	if label != "" {
		t.w.Printf("%s: ", label)
	}
	text, err := t.reader.ReadString('\n')
	return strings.TrimSpace(text), err
}

// PromptData prompts for secret data based on the secret type.
func (t *TUIPrompter) PromptData(secretType string) string {
	switch secretType {
	case "login", "login_secret":
		return t.promptLogin()
	case "note", "note_secret":
		return t.promptNote()
	case "card", "card_secret":
		return t.promptCard()
	case "otp", "otp_secret":
		return t.promptOTP()
	case "file", "file_secret":
		return t.promptFile()
	default:
		return t.promptNote()
	}
}

func (t *TUIPrompter) promptLogin() string {
	login, _ := t.PromptField("Login/Username")
	password, _ := t.PromptField("Password")
	url, _ := t.PromptField("URL (optional)")
	data, _ := json.Marshal(map[string]any{
		"login":    login,
		"password": password,
		"url":      url,
	})
	return string(data)
}

// ReadAll reads all content from the reader until EOF
func (t *TUIPrompter) ReadAll() (string, error) {
	var content strings.Builder
	_, err := io.Copy(&content, t.reader)
	return content.String(), err
}

func (t *TUIPrompter) promptNote() string {
	t.w.Println("Content (Ctrl+D to finish):")
	content, _ := t.ReadAll()
	data, _ := json.Marshal(map[string]any{
		"content": content,
	})
	return string(data)
}

func (t *TUIPrompter) promptCard() string {
	number, _ := t.PromptField("Card number")
	holder, _ := t.PromptField("Holder name")
	expiry, _ := t.PromptField("Expiry (MM/YY)")
	cvv, _ := t.PromptField("CVV")

	parts := strings.Split(expiry, "/")
	mm, yy := "", ""
	if len(parts) == 2 {
		mm, yy = parts[0], parts[1]
	}

	data, _ := json.Marshal(map[string]any{
		"number":      number,
		"holder_name": holder,
		"expiry_mm":   mm,
		"expiry_yy":   yy,
		"cvv":         cvv,
	})
	return string(data)
}

func (t *TUIPrompter) promptOTP() string {
	secret, _ := t.PromptField("Secret key")
	issuer, _ := t.PromptField("Issuer (optional)")
	account, _ := t.PromptField("Account (optional)")
	data, _ := json.Marshal(map[string]any{
		"secret":  secret,
		"type":    "totp",
		"digits":  6,
		"period":  30,
		"issuer":  issuer,
		"account": account,
	})
	return string(data)
}

func (t *TUIPrompter) promptFile() string {
	filename, _ := t.PromptField("Filename")
	if filename == "" {
		return ""
	}
	mime, _ := t.PromptField("MIME type (or Enter for application/octet-stream)")
	if mime == "" {
		mime = "application/octet-stream"
	}
	path, _ := t.PromptField("File path")
	if path == "" {
		return ""
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	dataB64 := base64.StdEncoding.EncodeToString(data)
	dataMap := map[string]any{
		"filename": filename,
		"mime":     mime,
		"size":     len(data),
		"content":  dataB64,
	}
	result, _ := json.Marshal(dataMap)
	return string(result)
}
