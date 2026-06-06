package response

import (
	"fmt"
	"httpfromtcp/internal/headers"
	"io"
)

type Statuscode int

const (
	StatusOK                  Statuscode = 200
	StatusBadRequest          Statuscode = 400
	StatusInternalServerError Statuscode = 500
)

type Writer struct {
	Writer io.Writer
}

func NewWriter(writer io.Writer) *Writer {
	return &Writer{Writer: writer}
}
func (w *Writer) WriteStatusLine(statusCode Statuscode) error {
	var statusline string
	switch statusCode {
	case StatusOK:
		statusline = "HTTP/1.1 200 OK\r\n"
	case StatusBadRequest:
		statusline = "HTTP/1.1 400 Bad Request\r\n"
	case StatusInternalServerError:
		statusline = "HTTP/1.1 500 Internal Server Error\r\n"
	default:
		statusline = ""
	}
	_, err := w.Writer.Write([]byte(statusline))
	if err != nil {
		return err
	}
	return nil
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()
	h.Set("Content-Length", fmt.Sprintf("%d", contentLen))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")
	return h
}

func (w *Writer) WriteHeaders(h headers.Headers) error {
	for k, v := range h {
		_, err := w.Writer.Write([]byte(fmt.Sprintf("%s: %s\r\n", k, v)))
		if err != nil {
			return err
		}
	}
	_, err := w.Writer.Write([]byte("\r\n"))
	return err
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	return n, err

}
