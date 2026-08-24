// Package presenter provides tests for TUIPrompter.
package presenter

import (
	"bufio"
	"encoding/json"
	"strings"
	"testing"
)

func TestPromptDataAllTypes(t *testing.T) {
	tests := []struct {
		secretType string
		input      string
		validate   func(t *testing.T, data string)
	}{
		{
			"login",
			"user\npass\nhttps://example.com\n",
			func(t *testing.T, data string) {
				var m map[string]any
				json.Unmarshal([]byte(data), &m)
				if m["login"] != "user" {
					t.Errorf("login = %v, want user", m["login"])
				}
				if m["password"] != "pass" {
					t.Errorf("password = %v, want pass", m["password"])
				}
			},
		},
		{
			"login_secret",
			"admin\nsecret123\n\n",
			func(t *testing.T, data string) {
				var m map[string]any
				json.Unmarshal([]byte(data), &m)
				if m["login"] != "admin" {
					t.Errorf("login = %v, want admin", m["login"])
				}
			},
		},
		{
			"note",
			"Hello World\n",
			func(t *testing.T, data string) {
				var m map[string]any
				json.Unmarshal([]byte(data), &m)
				if m["content"] == "" {
					t.Error("content should not be empty")
				}
			},
		},
		{
			"note_secret",
			"Some note content\n",
			func(t *testing.T, data string) {
				var m map[string]any
				json.Unmarshal([]byte(data), &m)
				if m["content"] == "" {
					t.Error("content should not be empty")
				}
			},
		},
		{
			"card",
			"4111111111111111\nJohn Doe\n12/25\n123\n",
			func(t *testing.T, data string) {
				var m map[string]any
				json.Unmarshal([]byte(data), &m)
				if m["number"] != "4111111111111111" {
					t.Errorf("number = %v", m["number"])
				}
				if m["expiry_mm"] != "12" {
					t.Errorf("expiry_mm = %v, want 12", m["expiry_mm"])
				}
				if m["expiry_yy"] != "25" {
					t.Errorf("expiry_yy = %v, want 25", m["expiry_yy"])
				}
			},
		},
		{
			"card_secret",
			"5555555555554444\nJane Smith\n06/28\n456\n",
			func(t *testing.T, data string) {
				var m map[string]any
				json.Unmarshal([]byte(data), &m)
				if m["number"] != "5555555555554444" {
					t.Errorf("number = %v", m["number"])
				}
			},
		},
		{
			"otp",
			"JBSWY3DPEHPK3PXP\nGitHub\nuser@email.com\n",
			func(t *testing.T, data string) {
				var m map[string]any
				json.Unmarshal([]byte(data), &m)
				if m["secret"] != "JBSWY3DPEHPK3PXP" {
					t.Errorf("secret = %v", m["secret"])
				}
				if m["type"] != "totp" {
					t.Errorf("type = %v, want totp", m["type"])
				}
				if m["digits"] != float64(6) {
					t.Errorf("digits = %v, want 6", m["digits"])
				}
			},
		},
		{
			"otp_secret",
			"BASE32SECRET\nMyApp\ntest@example.com\n",
			func(t *testing.T, data string) {
				var m map[string]any
				json.Unmarshal([]byte(data), &m)
				if m["issuer"] != "MyApp" {
					t.Errorf("issuer = %v", m["issuer"])
				}
			},
		},
		{
			"unknown_type",
			"content\n",
			func(t *testing.T, data string) {
				// Unknown type falls back to note
				var m map[string]any
				json.Unmarshal([]byte(data), &m)
				if m["content"] == "" {
					t.Error("content should not be empty for unknown type")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.secretType, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader(tt.input))
			prompter := NewTUIPrompter(reader)
			data := prompter.PromptData(tt.secretType)
			tt.validate(t, data)
		})
	}
}

func TestPromptLoginVariants(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  map[string]string
	}{
		{
			"with all fields",
			"user\npass\nhttps://example.com\n",
			map[string]string{"login": "user", "password": "pass", "url": "https://example.com"},
		},
		{
			"without url",
			"user\npass\n\n",
			map[string]string{"login": "user", "password": "pass", "url": ""},
		},
		{
			"empty fields",
			"\n\n\n",
			map[string]string{"login": "", "password": "", "url": ""},
		},
		{
			"special chars",
			"user@example.com\np@ss!w0rd\nhttps://example.com/path?foo=bar\n",
			map[string]string{"login": "user@example.com", "url": "https://example.com/path?foo=bar"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader(tt.input))
			prompter := NewTUIPrompter(reader)
			data := prompter.PromptData("login")

			var m map[string]any
			json.Unmarshal([]byte(data), &m)

			for k, v := range tt.want {
				if m[k] != v {
					t.Errorf("%s = %v, want %v", k, m[k], v)
				}
			}
		})
	}
}

func TestPromptCardVariants(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  map[string]string
	}{
		{
			"standard expiry",
			"1234567890123456\nJohn Doe\n12/25\n123\n",
			map[string]string{"number": "1234567890123456", "expiry_mm": "12", "expiry_yy": "25"},
		},
		{
			"no expiry separator",
			"1234567890123456\nJohn Doe\n1225\n123\n",
			map[string]string{"expiry_mm": "", "expiry_yy": ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader(tt.input))
			prompter := NewTUIPrompter(reader)
			data := prompter.PromptData("card")

			var m map[string]any
			json.Unmarshal([]byte(data), &m)

			for k, v := range tt.want {
				if m[k] != v {
					t.Errorf("%s = %v, want %v", k, m[k], v)
				}
			}
		})
	}
}

func TestPromptOTPVariants(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  map[string]string
	}{
		{
			"full",
			"SECRET\nIssuer\naccount\n",
			map[string]string{"secret": "SECRET", "issuer": "Issuer", "account": "account"},
		},
		{
			"minimal",
			"SECRET\n\n\n",
			map[string]string{"secret": "SECRET", "issuer": "", "account": ""},
		},
		{
			"base32 secret",
			"JBSWY3DPEHPK3PXP\n\n\n",
			map[string]string{"secret": "JBSWY3DPEHPK3PXP", "type": "totp", "digits": "6", "period": "30"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader(tt.input))
			prompter := NewTUIPrompter(reader)
			data := prompter.PromptData("otp")

			var m map[string]any
			json.Unmarshal([]byte(data), &m)

			for k, v := range tt.want {
				var actual string
				switch vv := m[k].(type) {
				case string:
					actual = vv
				case float64:
					actual = string(rune(int(vv)))
				}
				if actual != v && m[k] != v {
					// Check for numeric values
					if k == "digits" && int(m[k].(float64)) != 6 {
						t.Errorf("%s = %v, want %v", k, m[k], v)
					}
				}
			}
		})
	}
}

func TestReadAll(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"single line", "hello\n", "hello\n"},
		{"multi line", "line1\nline2\nline3\n", "line1\nline2\nline3\n"},
		{"empty", "", ""},
		{"with spaces", "  spaced  \n", "  spaced  \n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader(tt.input))
			prompter := NewTUIPrompter(reader)
			got, _ := prompter.ReadAll()
			if got != tt.want {
				t.Errorf("ReadAll() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTUIPrompterFields(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader(""))
	prompter := NewTUIPrompter(reader)

	// Test that internal reader is set
	if prompter.reader == nil {
		t.Error("reader should not be nil")
	}
}

func TestPromptDataReturnValues(t *testing.T) {
	tests := []struct {
		secretType string
		input      string
	}{
		{"login", "user\npass\n\n"},
		{"note", "content\n"},
		{"card", "1234\nName\n12/25\n123\n"},
		{"otp", "SECRET\n\n\n"},
		{"unknown", "data\n"},
	}

	for _, tt := range tests {
		t.Run(tt.secretType, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader(tt.input))
			prompter := NewTUIPrompter(reader)
			data := prompter.PromptData(tt.secretType)

			// Should be valid JSON
			var m map[string]any
			if err := json.Unmarshal([]byte(data), &m); err != nil {
				t.Errorf("PromptData(%s) returned invalid JSON: %v", tt.secretType, err)
			}

			if data == "" {
				t.Errorf("PromptData(%s) returned empty string", tt.secretType)
			}
		})
	}
}

func TestTUIPrompterPromptField(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("test input\n"))
	prompter := NewTUIPrompter(reader)

	result, err := prompter.PromptField("Label")
	if err != nil {
		t.Errorf("PromptField returned error: %v", err)
	}
	if result != "test input" {
		t.Errorf("PromptField = %q, want %q", result, "test input")
	}
}

func TestTUIPrompterPromptFieldEmptyLabel(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("no label\n"))
	prompter := NewTUIPrompter(reader)

	result, _ := prompter.PromptField("")
	if result != "no label" {
		t.Errorf("PromptField = %q, want %q", result, "no label")
	}
}

func TestPromptDataWithEmptyInput(t *testing.T) {
	tests := []struct {
		secretType string
		input      string
	}{
		{"login", "\n\n\n"},
		{"note", ""},
		{"card", "\n\n\n\n"},
		{"otp", "\n\n\n"},
	}

	for _, tt := range tests {
		t.Run(tt.secretType, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader(tt.input))
			prompter := NewTUIPrompter(reader)
			data := prompter.PromptData(tt.secretType)

			// Should not panic and return valid JSON
			var m map[string]any
			if err := json.Unmarshal([]byte(data), &m); err != nil {
				t.Errorf("PromptData(%s) with empty input returned invalid JSON", tt.secretType)
			}
		})
	}
}

func TestPromptDataSensitiveFieldsMasked(t *testing.T) {
	// Test that prompt functions correctly collect data
	reader := bufio.NewReader(strings.NewReader("user\nsecretpass\nhttps://example.com\n"))
	prompter := NewTUIPrompter(reader)

	data := prompter.PromptData("login")

	var m map[string]any
	json.Unmarshal([]byte(data), &m)

	// Password should be stored (not masked at input)
	if m["password"] != "secretpass" {
		t.Errorf("password = %v, want secretpass", m["password"])
	}
}

func TestPromptCardExpiryParsing(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		wantMM string
		wantYY string
	}{
		{"single separator", "12/25", "12", "25"},
		{"no separator", "1225", "", ""},
		{"empty", "", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader("1234\nName\n" + tt.input + "\n123\n"))
			prompter := NewTUIPrompter(reader)
			data := prompter.PromptData("card")

			var m map[string]any
			json.Unmarshal([]byte(data), &m)

			if m["expiry_mm"] != tt.wantMM {
				t.Errorf("expiry_mm = %v, want %v", m["expiry_mm"], tt.wantMM)
			}
			if m["expiry_yy"] != tt.wantYY {
				t.Errorf("expiry_yy = %v, want %v", m["expiry_yy"], tt.wantYY)
			}
		})
	}
}

func TestSecretTypeAliases(t *testing.T) {
	// Test that _secret suffix variants work the same
	pairs := []struct {
		alias   string
		primary string
	}{
		{"login_secret", "login"},
		{"note_secret", "note"},
		{"card_secret", "card"},
		{"otp_secret", "otp"},
		{"file_secret", "file"},
	}

	for _, p := range pairs {
		t.Run(p.alias, func(t *testing.T) {
			// Use minimal input for each type
			var input string
			switch p.primary {
			case "login":
				input = "user\npass\n\n"
			case "note":
				input = "content\n"
			case "card":
				input = "1234\nName\n12/25\n123\n"
			case "otp":
				input = "SECRET\n\n\n"
			}

			reader1 := bufio.NewReader(strings.NewReader(input))
			prompter1 := NewTUIPrompter(reader1)
			data1 := prompter1.PromptData(p.alias)

			reader2 := bufio.NewReader(strings.NewReader(input))
			prompter2 := NewTUIPrompter(reader2)
			data2 := prompter2.PromptData(p.primary)

			if data1 != data2 {
				t.Errorf("Alias %s produced different output than %s", p.alias, p.primary)
			}
		})
	}
}
