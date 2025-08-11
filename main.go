package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/color"
	"io"
	"net/http"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type RequestData struct {
	Method  string
	URL     string
	Headers map[string]string
	Body    string
}

type ResponseData struct {
	StatusCode int
	Status     string
	Headers    http.Header
	Body       string
	Duration   time.Duration
	Size       int64
}

func main() {
	myApp := app.New()
	myApp.Settings().SetTheme(&darkTheme{})
	myWindow := myApp.NewWindow("Thunder Client - HTTP Testing Tool")
	myWindow.Resize(fyne.NewSize(1200, 800))

	// Bindings para dados reativas
	urlBinding := binding.NewString()
	urlBinding.Set("https://jsonplaceholder.typicode.com/posts/1")
	
	methodBinding := binding.NewString()
	methodBinding.Set("GET")
	
	bodyBinding := binding.NewString()
	responseBinding := binding.NewString()
	statusBinding := binding.NewString()

	// Headers storage
	headers := make(map[string]string)

	// Método selector
	methodSelect := widget.NewSelect([]string{"GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS"}, func(value string) {
		methodBinding.Set(value)
	})
	methodSelect.SetSelected("GET")

	// URL input
	urlEntry := widget.NewEntryWithData(urlBinding)
	urlEntry.SetPlaceHolder("Enter URL...")

	// Headers section
	headersContainer := container.NewVBox()
	
	addHeaderBtn := widget.NewButton("+ Add Header", func() {
		keyEntry := widget.NewEntry()
		keyEntry.SetPlaceHolder("Header name")
		valueEntry := widget.NewEntry()
		valueEntry.SetPlaceHolder("Header value")
		
		removeBtn := widget.NewButton("Remove", nil)
		headerRow := container.NewBorder(nil, nil, nil, removeBtn, 
			container.NewHBox(keyEntry, valueEntry))
		
		removeBtn.OnTapped = func() {
			if keyEntry.Text != "" {
				delete(headers, keyEntry.Text)
			}
			headersContainer.Remove(headerRow)
		}
		
		keyEntry.OnChanged = func(key string) {
			if key != "" && valueEntry.Text != "" {
				headers[key] = valueEntry.Text
			}
		}
		
		valueEntry.OnChanged = func(value string) {
			if keyEntry.Text != "" && value != "" {
				headers[keyEntry.Text] = value
			}
		}
		
		headersContainer.Add(headerRow)
	})

	// Body input
	bodyEntry := widget.NewMultiLineEntry()
	bodyEntry.Bind(bodyBinding)
	bodyEntry.SetPlaceHolder("Request body (JSON, XML, text...)")
	bodyEntry.Resize(fyne.NewSize(400, 200))

	// Response area
	responseEntry := widget.NewMultiLineEntry()
	responseEntry.Bind(responseBinding)
	responseEntry.MultiLine = true
	responseEntry.Wrapping = fyne.TextWrapWord

	// Status label
	statusLabel := widget.NewLabelWithData(statusBinding)
	statusLabel.TextStyle.Bold = true

	// Send button
	sendBtn := widget.NewButton("Send Request", func() {
		method, _ := methodBinding.Get()
		url, _ := urlBinding.Get()
		body, _ := bodyBinding.Get()

		if url == "" {
			statusBinding.Set("❌ Error: URL is required")
			return
		}

		statusBinding.Set("🔄 Sending request...")
		
		go func() {
			response := sendRequest(RequestData{
				Method:  method,
				URL:     url,
				Headers: headers,
				Body:    body,
			})
			
			// Format response
			responseText := formatResponse(response)
			responseBinding.Set(responseText)
			
			statusText := fmt.Sprintf("✅ %s | %dms | %s", 
				response.Status, 
				response.Duration.Milliseconds(),
				formatSize(response.Size))
			statusBinding.Set(statusText)
		}()
	})
	sendBtn.Importance = widget.HighImportance

	// Clear button
	clearBtn := widget.NewButton("Clear", func() {
		responseBinding.Set("")
		statusBinding.Set("Ready")
	})

	// Layout
	leftPanel := container.NewVBox(
		widget.NewCard("Request", "", container.NewVBox(
			container.NewBorder(nil, nil, 
				widget.NewLabel("Method:"), nil, methodSelect),
			widget.NewLabel("URL:"),
			urlEntry,
			widget.NewLabel("Headers:"),
			container.NewVBox(addHeaderBtn, headersContainer),
			widget.NewLabel("Body:"),
			container.NewScroll(bodyEntry),
		)),
		container.NewHBox(sendBtn, clearBtn),
	)

	rightPanel := container.NewVBox(
		widget.NewCard("Response", "", container.NewVBox(
			statusLabel,
			container.NewScroll(responseEntry),
		)),
	)

	content := container.NewHSplit(leftPanel, rightPanel)
	content.SetOffset(0.4)

	myWindow.SetContent(content)
	statusBinding.Set("Ready")
	
	myWindow.ShowAndRun()
}

func sendRequest(req RequestData) ResponseData {
	start := time.Now()
	
	var bodyReader io.Reader
	if req.Body != "" {
		bodyReader = strings.NewReader(req.Body)
	}

	httpReq, err := http.NewRequest(req.Method, req.URL, bodyReader)
	if err != nil {
		return ResponseData{
			StatusCode: 0,
			Status:     "Error: " + err.Error(),
			Duration:   time.Since(start),
		}
	}

	// Add headers
	for key, value := range req.Headers {
		httpReq.Header.Set(key, value)
	}

	// Set default content-type for POST/PUT requests with body
	if req.Body != "" && httpReq.Header.Get("Content-Type") == "" {
		if isJSON(req.Body) {
			httpReq.Header.Set("Content-Type", "application/json")
		} else {
			httpReq.Header.Set("Content-Type", "text/plain")
		}
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return ResponseData{
			StatusCode: 0,
			Status:     "Error: " + err.Error(),
			Duration:   time.Since(start),
		}
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return ResponseData{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
			Headers:    resp.Header,
			Body:       "Error reading response: " + err.Error(),
			Duration:   time.Since(start),
			Size:       0,
		}
	}

	return ResponseData{
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Headers:    resp.Header,
		Body:       string(bodyBytes),
		Duration:   time.Since(start),
		Size:       int64(len(bodyBytes)),
	}
}

func formatResponse(resp ResponseData) string {
	var buf bytes.Buffer
	
	// Status line
	buf.WriteString(fmt.Sprintf("HTTP/1.1 %s\n", resp.Status))
	buf.WriteString(fmt.Sprintf("Duration: %dms\n", resp.Duration.Milliseconds()))
	buf.WriteString(fmt.Sprintf("Size: %s\n\n", formatSize(resp.Size)))
	
	// Headers
	buf.WriteString("=== HEADERS ===\n")
	for key, values := range resp.Headers {
		for _, value := range values {
			buf.WriteString(fmt.Sprintf("%s: %s\n", key, value))
		}
	}
	
	buf.WriteString("\n=== BODY ===\n")
	
	// Try to format JSON
	if resp.Body != "" {
		if formatted, err := formatJSON(resp.Body); err == nil {
			buf.WriteString(formatted)
		} else {
			buf.WriteString(resp.Body)
		}
	}
	
	return buf.String()
}

func formatJSON(jsonStr string) (string, error) {
	var obj interface{}
	if err := json.Unmarshal([]byte(jsonStr), &obj); err != nil {
		return "", err
	}
	
	formatted, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return "", err
	}
	
	return string(formatted), nil
}

func isJSON(str string) bool {
	var js json.RawMessage
	return json.Unmarshal([]byte(str), &js) == nil
}

func formatSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	} else if bytes < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(bytes)/1024)
	} else {
		return fmt.Sprintf("%.1f MB", float64(bytes)/(1024*1024))
	}
}

// Dark theme
type darkTheme struct{}

func (d *darkTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.NRGBA{0x20, 0x20, 0x20, 0xff}
	case theme.ColorNameButton:
		return color.NRGBA{0x30, 0x30, 0x30, 0xff}
	case theme.ColorNameForeground:
		return color.NRGBA{0xff, 0xff, 0xff, 0xff}
	default:
		return theme.DefaultTheme().Color(name, variant)
	}
}

func (d *darkTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (d *darkTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (d *darkTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}