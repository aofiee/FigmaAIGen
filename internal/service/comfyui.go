package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type ComfyUIClient struct {
	baseURL     string
	httpClient  *http.Client
	storagePath string
}

func NewComfyUIClient(baseURL, storagePath string) *ComfyUIClient {
	return &ComfyUIClient{
		baseURL:     baseURL,
		httpClient:  &http.Client{Timeout: 30 * time.Second},
		storagePath: storagePath,
	}
}

type PromptRequest struct {
	Prompt   map[string]interface{} `json:"prompt"`
	ClientID string                 `json:"client_id"`
}

type PromptResponse struct {
	PromptID string `json:"prompt_id"`
}

// QueuePrompt submits a workflow to ComfyUI and returns the prompt ID.
func (c *ComfyUIClient) QueuePrompt(workflow map[string]interface{}) (string, error) {
	clientID := uuid.New().String()
	reqBody := PromptRequest{
		Prompt:   workflow,
		ClientID: clientID,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal workflow: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/prompt", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to submit prompt: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("comfyui returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var result PromptResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.PromptID, nil
}

// WaitForCompletion connects via WebSocket and waits for the prompt to finish.
func (c *ComfyUIClient) WaitForCompletion(promptID string, onProgress func(int)) error {
	wsURL := "ws" + c.baseURL[4:] + "/ws?clientId=" + uuid.New().String()
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		return fmt.Errorf("failed to connect websocket: %w", err)
	}
	defer conn.Close()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			return fmt.Errorf("websocket read error: %w", err)
		}

		var msg map[string]interface{}
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		msgType, _ := msg["type"].(string)
		data, _ := msg["data"].(map[string]interface{})

		switch msgType {
		case "progress":
			if val, ok := data["value"].(float64); ok {
				if max, ok := data["max"].(float64); ok && max > 0 {
					pct := int((val / max) * 100)
					if onProgress != nil {
						onProgress(pct)
					}
				}
			}
		case "executed":
			if pid, _ := data["prompt_id"].(string); pid == promptID {
				return nil
			}
		case "execution_error":
			if pid, _ := data["prompt_id"].(string); pid == promptID {
				return fmt.Errorf("comfyui execution error: %v", data)
			}
		}
	}
}

// GetOutputImages retrieves the output image filenames for a completed prompt.
func (c *ComfyUIClient) GetOutputImages(promptID string) ([]string, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/history/" + promptID)
	if err != nil {
		return nil, fmt.Errorf("failed to get history: %w", err)
	}
	defer resp.Body.Close()

	var history map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&history); err != nil {
		return nil, fmt.Errorf("failed to decode history: %w", err)
	}

	promptData, ok := history[promptID].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("prompt %s not found in history", promptID)
	}

	outputs, ok := promptData["outputs"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("no outputs found for prompt %s", promptID)
	}

	var filenames []string
	for _, nodeOutput := range outputs {
		nodeMap, ok := nodeOutput.(map[string]interface{})
		if !ok {
			continue
		}
		images, ok := nodeMap["images"].([]interface{})
		if !ok {
			continue
		}
		for _, img := range images {
			imgMap, ok := img.(map[string]interface{})
			if !ok {
				continue
			}
			if filename, ok := imgMap["filename"].(string); ok {
				filenames = append(filenames, filename)
			}
		}
	}

	return filenames, nil
}

// DownloadImage downloads a generated image from ComfyUI output.
func (c *ComfyUIClient) DownloadImage(filename, jobID string) (string, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/view?filename=" + filename)
	if err != nil {
		return "", fmt.Errorf("failed to download image: %w", err)
	}
	defer resp.Body.Close()

	outputDir := filepath.Join(c.storagePath, "outputs", jobID)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create output dir: %w", err)
	}

	outputPath := filepath.Join(outputDir, filename)
	f, err := os.Create(outputPath)
	if err != nil {
		return "", fmt.Errorf("failed to create output file: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, resp.Body); err != nil {
		return "", fmt.Errorf("failed to write output file: %w", err)
	}

	return outputPath, nil
}

// UploadImage uploads a reference image to ComfyUI's input directory.
func (c *ComfyUIClient) UploadImage(imagePath string) (string, error) {
	file, err := os.Open(imagePath)
	if err != nil {
		return "", fmt.Errorf("failed to open image: %w", err)
	}
	defer file.Close()

	var buf bytes.Buffer
	writer := io.MultiWriter(&buf)

	// Read file into buffer for multipart upload
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	// Build multipart form
	boundary := "---figmaigen-boundary"
	buf.Reset()
	fmt.Fprintf(writer, "--%s\r\n", boundary)
	fmt.Fprintf(writer, "Content-Disposition: form-data; name=\"image\"; filename=\"%s\"\r\n", filepath.Base(imagePath))
	fmt.Fprintf(writer, "Content-Type: application/octet-stream\r\n\r\n")
	buf.Write(fileBytes)
	fmt.Fprintf(writer, "\r\n--%s--\r\n", boundary)

	req, err := http.NewRequest("POST", c.baseURL+"/upload/image", &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "multipart/form-data; boundary="+boundary)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to upload image: %w", err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	if name, ok := result["name"].(string); ok {
		return name, nil
	}
	return filepath.Base(imagePath), nil
}

// IsHealthy checks if ComfyUI server is responsive.
func (c *ComfyUIClient) IsHealthy() bool {
	resp, err := c.httpClient.Get(c.baseURL + "/system_stats")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}
