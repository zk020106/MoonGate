package bastion

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Static XOR mask embedded in Venustech USM V6 tunnel.exe.
const tunnelKeyMaskHex = "B00DDF9D93E199EFEAE967805E0A5228"

var (
	reTagToolName   = regexp.MustCompile(`(?is)<toolname>.*?</toolname>`)
	reTagToolPath   = regexp.MustCompile(`(?is)<toolpath>.*?</toolpath>`)
	reTagToolVerify = regexp.MustCompile(`(?is)<toolverify>.*?</toolverify>`)
	reTagResName    = regexp.MustCompile(`(?is)<resname>(.*?)</resname>`)
)

func deriveTunnelAESKey(rawKey []byte) ([]byte, error) {
	if len(rawKey) != 16 {
		return nil, fmt.Errorf("invalid tunnel key header length: %d", len(rawKey))
	}
	mask, err := hex.DecodeString(tunnelKeyMaskHex)
	if err != nil || len(mask) != 16 {
		return nil, errors.New("invalid tunnel key mask")
	}
	aesKey := make([]byte, 16)
	for i := 0; i < 16; i++ {
		aesKey[i] = rawKey[i] ^ mask[i]
	}
	return aesKey, nil
}

// DecryptTunnelParam decodes the hex response.parameter from Site&a=getParameter
// and decrypts the inner AES-128-CBC JSON/XML payload used by tunnel.exe.
func DecryptTunnelParam(hexParam string) (rawKey []byte, payload string, err error) {
	fileBytes, err := hex.DecodeString(strings.TrimSpace(hexParam))
	if err != nil {
		return nil, "", fmt.Errorf("decode parameter hex: %w", err)
	}
	return DecryptTunnelFileBytes(fileBytes)
}

// DecryptTunnelFileBytes decrypts raw vbh*.tmp bytes (16-byte raw key header + raw AES-128-CBC ciphertext).
func DecryptTunnelFileBytes(fileBytes []byte) (rawKey []byte, payload string, err error) {
	if len(fileBytes) < 32 {
		return nil, "", fmt.Errorf("tunnel payload too short: %d bytes", len(fileBytes))
	}
	rawKey = append([]byte(nil), fileBytes[:16]...)
	ciphertext := fileBytes[16:]
	if len(ciphertext) == 0 || len(ciphertext)%aes.BlockSize != 0 {
		return nil, "", fmt.Errorf("invalid ciphertext block length: %d", len(ciphertext))
	}

	aesKey, err := deriveTunnelAESKey(rawKey)
	if err != nil {
		return nil, "", err
	}

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, "", err
	}
	iv := make([]byte, aes.BlockSize) // 16 zero bytes
	plain := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plain, ciphertext)

	// tunnel.exe uses EVP_CIPHER_CTX_set_padding(ctx, 0) with trailing zero bytes.
	plain = trimNullPadding(plain)
	return rawKey, string(plain), nil
}

// EncryptTunnelFileBytes re-encrypts modified JSON/XML back into the exact binary vbh*.tmp format for tunnel.exe.
func EncryptTunnelFileBytes(rawKey []byte, payload string) ([]byte, error) {
	aesKey, err := deriveTunnelAESKey(rawKey)
	if err != nil {
		return nil, err
	}
	plain := []byte(payload)
	rem := len(plain) % aes.BlockSize
	if rem != 0 {
		pad := make([]byte, aes.BlockSize-rem)
		plain = append(plain, pad...)
	}
	if len(plain) == 0 {
		plain = make([]byte, aes.BlockSize)
	}

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, err
	}
	iv := make([]byte, aes.BlockSize)
	ciphertext := make([]byte, len(plain))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ciphertext, plain)

	out := make([]byte, 0, 16+len(ciphertext))
	out = append(out, rawKey...)
	out = append(out, ciphertext...)
	return out, nil
}

func trimNullPadding(b []byte) []byte {
	end := len(b)
	for end > 0 && b[end-1] == 0 {
		end--
	}
	return b[:end]
}

func xmlEscapeText(s string) string {
	var sb strings.Builder
	_ = xml.EscapeText(&sb, []byte(s))
	return sb.String()
}

// RewriteTunnelPayload overrides worktool.toolname, worktool.toolpath, and sets toolverify=0
// in both Venustech V6 JSON payloads and legacy XML payloads so tunnel.exe always launches our chosen local tool.
func RewriteTunnelPayload(payload string, toolName string, toolPath string) (string, error) {
	trimmed := strings.TrimSpace(payload)
	if strings.HasPrefix(trimmed, "{") {
		var root map[string]any
		if err := json.Unmarshal([]byte(trimmed), &root); err != nil {
			return "", fmt.Errorf("parse tunnel JSON payload: %w", err)
		}
		wt, ok := root["worktool"].(map[string]any)
		if !ok || wt == nil {
			return "", errors.New("tunnel JSON payload missing worktool object")
		}
		if toolName != "" {
			wt["toolname"] = toolName
		}
		if toolPath != "" {
			wt["toolpath"] = toolPath
		}
		wt["toolverify"] = 0

		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(root); err != nil {
			return "", fmt.Errorf("marshal tunnel JSON payload: %w", err)
		}
		return strings.TrimRight(buf.String(), "\r\n"), nil
	}

	// Legacy XML fallback
	out := payload
	if toolName != "" {
		repl := "<toolname>" + xmlEscapeText(toolName) + "</toolname>"
		if reTagToolName.MatchString(out) {
			out = reTagToolName.ReplaceAllString(out, repl)
		}
	}
	if toolPath != "" {
		repl := "<toolpath>" + xmlEscapeText(toolPath) + "</toolpath>"
		if reTagToolPath.MatchString(out) {
			out = reTagToolPath.ReplaceAllString(out, repl)
		}
	}
	if reTagToolVerify.MatchString(out) {
		out = reTagToolVerify.ReplaceAllString(out, "<toolverify>0</toolverify>")
	}
	return out, nil
}

// ExtractTunnelResName reads resname or hostip from the decrypted tunnel JSON/XML payload if present.
func ExtractTunnelResName(payload string) string {
	trimmed := strings.TrimSpace(payload)
	if strings.HasPrefix(trimmed, "{") {
		var root struct {
			Worktool struct {
				Services []struct {
					ResName string `json:"resname"`
					HostIP  string `json:"hostip"`
				} `json:"services"`
			} `json:"worktool"`
		}
		if json.Unmarshal([]byte(trimmed), &root) == nil && len(root.Worktool.Services) > 0 {
			if s := strings.TrimSpace(root.Worktool.Services[0].ResName); s != "" {
				return s
			}
			if s := strings.TrimSpace(root.Worktool.Services[0].HostIP); s != "" {
				return s
			}
		}
		return ""
	}
	if m := reTagResName.FindStringSubmatch(payload); len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	return ""
}
