// Package presenter provides tests for presenter.
package presenter

import (
	"bufio"
	"strings"
	"testing"

	"github.com/tradekmv/gophkeeper.git/internal/model"
)

// ===== CLIOutput Tests =====

func TestCLIOutputPrintSecretsEmpty(t *testing.T) {
	p := NewCLIOutput(NullDevWriter())
	p.PrintSecrets([]model.SecretResponse{})
}

func TestCLIOutputPrintSecrets(t *testing.T) {
	p := NewCLIOutput(NullDevWriter())
	secrets := []model.SecretResponse{
		{ID: [16]byte{1}, Type: model.TypeLogin, Metadata: "test1"},
		{ID: [16]byte{2}, Type: model.TypeNote, Metadata: "test2"},
		{ID: [16]byte{3}, Type: model.TypeCard, Metadata: "test3"},
	}
	p.PrintSecrets(secrets)
}

func TestCLIOutputPrintSecret(t *testing.T) {
	p := NewCLIOutput(NullDevWriter())
	secret := &model.SecretResponse{
		ID:       [16]byte{1},
		Type:     model.TypeLogin,
		Metadata: "test",
		Data:     `{"login":"user","password":"secret"}`,
	}
	p.PrintSecret(secret)
}

func TestCLIOutputPrintSecretCard(t *testing.T) {
	p := NewCLIOutput(NullDevWriter())
	secret := &model.SecretResponse{
		ID:       [16]byte{1},
		Type:     model.TypeCard,
		Metadata: "card",
		Data:     `{"number":"1234567890123456","cvv":"123"}`,
	}
	p.PrintSecret(secret)
}

func TestCLIOutputPrintSecretOTP(t *testing.T) {
	p := NewCLIOutput(NullDevWriter())
	secret := &model.SecretResponse{
		ID:       [16]byte{1},
		Type:     model.TypeOTP,
		Metadata: "otp",
		Data:     `{"secret":"SECRET123"}`,
	}
	p.PrintSecret(secret)
}

func TestCLIOutputPrintSecretNote(t *testing.T) {
	p := NewCLIOutput(NullDevWriter())
	secret := &model.SecretResponse{
		ID:       [16]byte{1},
		Type:     model.TypeNote,
		Metadata: "note",
		Data:     `{"content":"test content"}`,
	}
	p.PrintSecret(secret)
}

// ===== TUIOutput Tests =====

func TestTUIOutputPrintSecretsEmpty(t *testing.T) {
	p := NewTUIOutput(NullDevWriter())
	p.PrintSecrets([]model.SecretResponse{})
}

func TestTUIOutputPrintSecrets(t *testing.T) {
	p := NewTUIOutput(NullDevWriter())
	secrets := []model.SecretResponse{
		{ID: [16]byte{1}, Type: model.TypeLogin, Metadata: "test"},
	}
	p.PrintSecrets(secrets)
}

func TestTUIOutputPrintSecretsMultiple(t *testing.T) {
	p := NewTUIOutput(NullDevWriter())
	secrets := []model.SecretResponse{
		{ID: [16]byte{1}, Type: model.TypeLogin, Metadata: "login1"},
		{ID: [16]byte{2}, Type: model.TypeNote, Metadata: "note1"},
		{ID: [16]byte{3}, Type: model.TypeCard, Metadata: "card1"},
	}
	p.PrintSecrets(secrets)
}

func TestTUIOutputPrintSecret(t *testing.T) {
	p := NewTUIOutput(NullDevWriter())
	secret := &model.SecretResponse{
		ID:       [16]byte{1},
		Type:     model.TypeLogin,
		Metadata: "test",
		Data:     `{"login":"user","password":"secret"}`,
	}
	p.PrintSecret(secret)
}

func TestTUIOutputPrintSecretCard(t *testing.T) {
	p := NewTUIOutput(NullDevWriter())
	secret := &model.SecretResponse{
		ID:       [16]byte{1},
		Type:     model.TypeCard,
		Metadata: "card",
		Data:     `{"number":"1234567890123456"}`,
	}
	p.PrintSecret(secret)
}

// ===== TUIPrompter Tests =====

func TestPromptCard(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("1234567890123456\nJohn Doe\n12\n25\n123\n"))
	data := promptCard(reader, NullDevWriter())
	if !strings.Contains(data, "1234567890123456") {
		t.Error("Card number should be in data")
	}
	if !strings.Contains(data, "John Doe") {
		t.Error("Holder name should be in data")
	}
}

func TestPromptFileEmpty(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("\n"))
	data := promptFile(reader, NullDevWriter())
	if data != "" {
		t.Error("Empty filename should return empty data")
	}
}

func TestPromptFilePathRequired(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("test.txt\ntext/plain\n\n"))
	data := promptFile(reader, NullDevWriter())
	if data != "" {
		t.Error("Empty file path should return empty data")
	}
}

func TestTUIPrompterField(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("test value\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	result, err := p.PromptField("Label")
	if err != nil {
		t.Errorf("PromptField error: %v", err)
	}
	if result != "test value" {
		t.Errorf("PromptField = %s, want test value", result)
	}
}

func TestTUIPrompterFieldEmpty(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	result, _ := p.PromptField("Label")
	if result != "" {
		t.Errorf("Empty input should return empty string")
	}
}

func TestTUIPrompterFieldWithSpaces(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("value with spaces\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	result, _ := p.PromptField("Label")
	if result != "value with spaces" {
		t.Errorf("PromptField = %s", result)
	}
}

// ===== PromptData Tests =====

func TestTUIPrompterDataLogin(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("user\npass\nhttps://example.com\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.PromptData("login")
	if !strings.Contains(data, "user") {
		t.Errorf("Should contain login, got: %s", data)
	}
	if !strings.Contains(data, "pass") {
		t.Errorf("Should contain password, got: %s", data)
	}
}

func TestTUIPrompterDataLoginMinimal(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("user\npass\n\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.PromptData("login")
	if !strings.Contains(data, "user") {
		t.Errorf("Should contain login")
	}
}

func TestTUIPrompterDataLoginSecret(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("user\npass\n\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.PromptData("login_secret")
	if !strings.Contains(data, "user") {
		t.Errorf("Should contain login")
	}
}

func TestTUIPrompterDataCard(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("1234567890123456\nJohn Doe\n12\n25\n123\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.PromptData("card")
	if !strings.Contains(data, "1234567890123456") {
		t.Errorf("Should contain card number, got: %s", data)
	}
}

func TestTUIPrompterDataCardSecret(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("1234567890123456\nJohn Doe\n12\n25\n123\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.PromptData("card_secret")
	if !strings.Contains(data, "John Doe") {
		t.Errorf("Should contain holder name")
	}
}

func TestTUIPrompterDataOTP(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("SECRET123\nGitHub\nuser@example.com\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.PromptData("otp")
	if !strings.Contains(data, "SECRET123") {
		t.Errorf("Should contain secret, got: %s", data)
	}
}

func TestTUIPrompterDataOTPMinimal(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("SECRET123\n\n\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.PromptData("otp")
	if !strings.Contains(data, "SECRET123") {
		t.Errorf("Should contain secret")
	}
}

func TestTUIPrompterDataOTPSecret(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("SECRET123\nGitHub\nuser@example.com\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.PromptData("otp_secret")
	if !strings.Contains(data, "SECRET123") {
		t.Errorf("Should contain secret")
	}
}

func TestTUIPrompterDataNote(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("test note content\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.PromptData("note")
	if !strings.Contains(data, "test note content") {
		t.Errorf("Should contain content, got: %s", data)
	}
}

func TestTUIPrompterDataNoteSecret(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("test note content\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.PromptData("note_secret")
	if !strings.Contains(data, "test note content") {
		t.Errorf("Should contain content")
	}
}

func TestTUIPrompterDataUnknown(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("test\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.PromptData("unknown")
	if data == "" {
		t.Errorf("Should return some data")
	}
}

func TestTUIPrompterDataVariants(t *testing.T) {
	types := []string{"login", "login_secret", "note", "note_secret", "card", "card_secret", "otp", "otp_secret"}

	for _, typ := range types {
		reader := bufio.NewReader(strings.NewReader("test\n"))
		p := NewTUIPrompterWithWriter(reader, NullDevWriter())
		data := p.PromptData(typ)
		if data == "" {
			t.Errorf("PromptData(%s) returned empty", typ)
		}
	}
}

// ===== TUIPrompter promptNote tests =====

func TestTUIPrompterPromptNote(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("test content\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.promptNote()
	if data == "" {
		t.Error("promptNote should return data")
	}
}

// ===== TUIPrompter promptCard tests =====

func TestTUIPrompterPromptCard(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("4111111111111111\nJohn\n12/25\n123\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.promptCard()
	if data == "" {
		t.Error("promptCard should return data")
	}
}

func TestTUIPrompterPromptCardNoSlash(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("4111111111111111\nJohn\n1225\n123\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.promptCard()
	if data == "" {
		t.Error("promptCard should return data even without slash")
	}
}

// ===== TUIPrompter promptOTP tests =====

func TestTUIPrompterPromptOTP(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("BASE32SECRET\nTestIssuer\nuser@account\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.promptOTP()
	if data == "" {
		t.Error("promptOTP should return data")
	}
}

// ===== TUIPrompter promptFile tests =====

func TestTUIPrompterPromptFileEmptyFilename(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.promptFile()
	if data != "" {
		t.Error("promptFile with empty filename should return empty string")
	}
}

func TestTUIPrompterPromptFileNoPath(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("file.txt\napplication/pdf\n\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.promptFile()
	if data != "" {
		t.Error("promptFile with empty path should return empty string")
	}
}

func TestTUIPrompterPromptFileInvalidPath(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("file.txt\n\n/tmp/fake.txt\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	data := p.promptFile()
	if data != "" {
		t.Error("promptFile with invalid path should return empty string")
	}
}

// ===== Edge Cases =====

func TestTUIPrompterMultipleFields(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("field1\nfield2\nfield3\nfield4\nfield5\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())

	f1, _ := p.PromptField("Field 1")
	f2, _ := p.PromptField("Field 2")
	f3, _ := p.PromptField("Field 3")
	f4, _ := p.PromptField("Field 4")
	f5, _ := p.PromptField("Field 5")

	if f1 != "field1" || f2 != "field2" || f3 != "field3" || f4 != "field4" || f5 != "field5" {
		t.Error("Multiple fields should work correctly")
	}
}

func TestTUIPrompterLongInput(t *testing.T) {
	longStr := strings.Repeat("a", 1000)
	reader := bufio.NewReader(strings.NewReader(longStr + "\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	result, _ := p.PromptField("Long")
	if result != longStr {
		t.Error("Long input should be preserved")
	}
}

func TestTUIPrompterSpecialChars(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("test!@#$%^&*()\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	result, _ := p.PromptField("Special")
	if result != "test!@#$%^&*()" {
		t.Errorf("Special chars should be preserved, got: %s", result)
	}
}

func TestTUIPrompterUnicode(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("тест\n"))
	p := NewTUIPrompterWithWriter(reader, NullDevWriter())
	result, _ := p.PromptField("Unicode")
	if result != "тест" {
		t.Errorf("Unicode should be preserved, got: %s", result)
	}
}

func TestPromptDataLogin(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("user\npass\nurl\n"))
	data := PromptDataWithWriter("login", reader, NullDevWriter())
	if !strings.Contains(data, "user") {
		t.Error("Login should be in data")
	}
}

func TestPromptDataNote(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("test content\n"))
	data := PromptDataWithWriter("note", reader, NullDevWriter())
	if !strings.Contains(data, "test content") {
		t.Error("Content should be in data")
	}
}

func TestPromptDataCard(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("1234567890123456\nJohn Doe\n12\n25\n123\n"))
	data := PromptDataWithWriter("card", reader, NullDevWriter())
	if !strings.Contains(data, "1234567890123456") {
		t.Error("Card number should be in data")
	}
}

func TestPromptDataOTP(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("JBSWY3DP\nSHA1\n6\n30\nMyApp\nuser@example.com\n"))
	data := PromptDataWithWriter("otp", reader, NullDevWriter())
	if !strings.Contains(data, "JBSWY3DP") {
		t.Error("Secret should be in data")
	}
}
