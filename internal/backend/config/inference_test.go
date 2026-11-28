package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func inferenceSecret(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "regolo-key")
	if err := os.WriteFile(path, []byte("private-inference-fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestInferenceConfigurationUsesPrivateFilesAndSeparateEndpoints(t *testing.T) {
	t.Setenv("IWA_REGOLO_API_KEY_FILE", inferenceSecret(t))
	t.Setenv("IWA_QWEN_ENDPOINT", "https://qwen.example/v1/chat/completions")
	t.Setenv("IWA_OCR_ENDPOINT", "https://ocr.example/v1/chat/completions")
	t.Setenv("IWA_OCR_ADAPTER", "local-chat")
	t.Setenv("IWA_INFERENCE_MAX_ATTEMPTS", "2")
	t.Setenv("IWA_INFERENCE_RETRY_BASE_SECONDS", "7")

	cfg, err := LoadInference()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Qwen.Model != "qwen3.8-27b" || cfg.OCR.Model != "deepseek-ocr-2" || cfg.OCR.Adapter != "local-chat" || cfg.Qwen.APIKey != "private-inference-fixture" || cfg.MaxAttempts != 2 || cfg.RetryBase != 7*time.Second {
		t.Fatalf("unexpected configuration: %#v", cfg)
	}
}

func TestInferenceConfigurationRejectsLeaksAndUnboundedRetries(t *testing.T) {
	secret := inferenceSecret(t)
	t.Setenv("IWA_REGOLO_API_KEY_FILE", secret)
	for _, attempts := range []string{"0", "4", "not-a-number"} {
		t.Setenv("IWA_INFERENCE_MAX_ATTEMPTS", attempts)
		if _, err := LoadInference(); err == nil {
			t.Fatalf("retry limit %q accepted", attempts)
		}
	}
	t.Setenv("IWA_INFERENCE_MAX_ATTEMPTS", "3")
	t.Setenv("IWA_QWEN_ENDPOINT", "https://user:private-inference-fixture@provider.example/v1")
	if _, err := LoadInference(); err == nil || strings.Contains(err.Error(), "private-inference-fixture") {
		t.Fatal("credential URL accepted or leaked")
	}
	t.Setenv("IWA_QWEN_ENDPOINT", "https://provider.example/v1?key=private-inference-fixture")
	if _, err := LoadInference(); err == nil || strings.Contains(err.Error(), "private-inference-fixture") {
		t.Fatal("credential query accepted or leaked")
	}
	t.Setenv("IWA_QWEN_ENDPOINT", "")
	t.Setenv("IWA_REGOLO_API_KEY_FILE", "/missing/private-inference-fixture")
	if _, err := LoadInference(); err == nil || strings.Contains(err.Error(), "private-inference-fixture") {
		t.Fatal("missing secret accepted or path leaked")
	}
}

func TestInferenceEndpointSpecificSecretOverridesSharedSecret(t *testing.T) {
	shared := inferenceSecret(t)
	ocr := filepath.Join(t.TempDir(), "ocr-key")
	if err := os.WriteFile(ocr, []byte("private-ocr-fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("IWA_REGOLO_API_KEY_FILE", shared)
	t.Setenv("IWA_OCR_API_KEY_FILE", ocr)
	cfg, err := LoadInference()
	if err != nil || cfg.Qwen.APIKey != "private-inference-fixture" || cfg.OCR.APIKey != "private-ocr-fixture" {
		t.Fatal("endpoint-specific credential was not isolated")
	}
}

func TestOCRWorkerDoesNotRequireQwenCredential(t *testing.T) {
	ocr := inferenceSecret(t)
	t.Setenv("IWA_REGOLO_API_KEY_FILE", "")
	t.Setenv("IWA_QWEN_API_KEY_FILE", "")
	t.Setenv("IWA_OCR_API_KEY_FILE", ocr)
	endpoint, err := LoadOCR()
	if err != nil || endpoint.Model != "deepseek-ocr-2" || endpoint.APIKey != "private-inference-fixture" {
		t.Fatalf("independent OCR configuration rejected: %#v %v", endpoint, err)
	}
}

func TestQwenWorkerDoesNotRequireOCRCredential(t *testing.T) {
	qwen := inferenceSecret(t)
	t.Setenv("IWA_REGOLO_API_KEY_FILE", "")
	t.Setenv("IWA_OCR_API_KEY_FILE", "")
	t.Setenv("IWA_QWEN_API_KEY_FILE", qwen)
	endpoint, err := LoadQwen()
	if err != nil || endpoint.Model != "qwen3.8-27b" || endpoint.APIKey != "private-inference-fixture" {
		t.Fatalf("independent Qwen configuration rejected: %#v %v", endpoint, err)
	}
}

func TestLocalPrimaryNeverReadsRemoteCredential(t *testing.T) {
	t.Setenv("IWA_REGOLO_API_KEY_FILE", "/missing/remote-key")
	for _, prefix := range []string{"IWA_QWEN", "IWA_OCR"} {
		t.Setenv(prefix+"_ADAPTER", "local-openai-chat")
		t.Setenv(prefix+"_ENDPOINT", "http://local-server:8081/v1/chat/completions")
		t.Setenv(prefix+"_MODEL", "qwen3.5-9b")
		t.Setenv(prefix+"_TIMEOUT_SECONDS", "600")
		t.Setenv(prefix+"_API_KEY_FILE", "")
	}
	cfg, err := LoadInference()
	if err != nil {
		t.Fatal(err)
	}
	for _, endpoint := range []InferenceEndpoint{cfg.Qwen, cfg.OCR} {
		if endpoint.APIKey != "local-no-key" || endpoint.Model != "qwen3.5-9b" || endpoint.Timeout != 600*time.Second {
			t.Fatal("local primary did not keep independent configuration")
		}
	}
	t.Setenv("IWA_QWEN_API_KEY_FILE", inferenceSecret(t))
	endpoint, err := LoadQwen()
	if err != nil || endpoint.APIKey != "private-inference-fixture" {
		t.Fatal("explicit local gateway credential was not used", err)
	}
}

func TestLocalPrimaryRequiresExplicitTargetAndBoundedTimeout(t *testing.T) {
	t.Setenv("IWA_QWEN_ADAPTER", "local-openai-chat")
	t.Setenv("IWA_QWEN_API_KEY_FILE", "")
	for _, test := range []struct{ endpoint, model, timeout string }{
		{"", "qwen3.5-9b", "90"},
		{"http://local-server:8081/v1/chat/completions", "", "90"},
		{"http://local-server:8081/v1/models", "qwen3.5-9b", "90"},
		{"http://local-server:8081/v1/chat/completions", "qwen3.5-9b", "0"},
		{"http://local-server:8081/v1/chat/completions", "qwen3.5-9b", "601"},
	} {
		t.Setenv("IWA_QWEN_ENDPOINT", test.endpoint)
		t.Setenv("IWA_QWEN_MODEL", test.model)
		t.Setenv("IWA_QWEN_TIMEOUT_SECONDS", test.timeout)
		if _, err := LoadQwen(); err == nil {
			t.Fatal("incomplete local target or unbounded timeout accepted", test)
		}
	}
}

// A provider credential never travels unencrypted: only the explicit local
// adapter accepts an http endpoint, and the refusal names the setting alone.
func TestRemoteInferenceEndpointsRequireHTTPS(t *testing.T) {
	for _, prefix := range []string{"IWA_QWEN", "IWA_OCR"} {
		for _, adapter := range []string{"", "openai-chat", "local-chat"} {
			t.Setenv("IWA_REGOLO_API_KEY_FILE", inferenceSecret(t))
			t.Setenv("IWA_QWEN_ENDPOINT", "")
			t.Setenv("IWA_OCR_ENDPOINT", "")
			t.Setenv("IWA_QWEN_ADAPTER", "")
			t.Setenv("IWA_OCR_ADAPTER", "")
			t.Setenv(prefix+"_ADAPTER", adapter)
			t.Setenv(prefix+"_ENDPOINT", "http://provider.internal.example:8080/v1/chat/completions")
			_, err := LoadInference()
			if err == nil {
				t.Fatalf("%s accepted a plain HTTP endpoint for adapter %q", prefix, adapter)
			}
			message := err.Error()
			if !strings.Contains(message, prefix+"_ENDPOINT") || strings.Contains(message, "provider.internal.example") || strings.Contains(message, "private-inference-fixture") {
				t.Fatalf("%s refusal must name the setting without the address or credential: %s", prefix, message)
			}
		}
	}
	t.Setenv("IWA_REGOLO_API_KEY_FILE", "/missing/remote-key")
	for _, prefix := range []string{"IWA_QWEN", "IWA_OCR"} {
		t.Setenv(prefix+"_ADAPTER", "local-openai-chat")
		t.Setenv(prefix+"_ENDPOINT", "http://local-server:8081/v1/chat/completions")
		t.Setenv(prefix+"_MODEL", "qwen3.5-9b")
		t.Setenv(prefix+"_API_KEY_FILE", "")
	}
	if cfg, err := LoadInference(); err != nil || cfg.Qwen.APIKey != "local-no-key" || cfg.OCR.APIKey != "local-no-key" {
		t.Fatalf("local adapter over HTTP rejected or read a remote credential: %v", err)
	}
	t.Setenv("IWA_REGOLO_API_KEY_FILE", inferenceSecret(t))
	t.Setenv("IWA_EMBEDDING_ENDPOINT", "http://provider.internal.example/v1/embeddings")
	if _, err := LoadEmbedding(); err == nil || strings.Contains(err.Error(), "provider.internal.example") {
		t.Fatalf("embedding endpoint over HTTP: %v", err)
	}
}
