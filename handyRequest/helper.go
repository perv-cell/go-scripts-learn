// помошник для get и post запросов.
package handyrequest

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type Handy struct {
	client  *http.Client
	uri     string
	headers map[string]string
	params  url.Values
	json    []byte
	form    string
	err     error
}

type HandyResponse struct {
	StatusCode int
	resp       *http.Response
	err        error
}

func NewHandy() *Handy {
	return &Handy{}
}

// OK возвращает true, если во время выполнения запроса
// не произошло ошибок, а код HTTP-статуса ответа равен 200
func (h *HandyResponse) OK() bool {
	if h.resp == nil {
		return false
	}
	return h.StatusCode == 200
}

// Bytes возвращает тело ответа как срез байт
func (h *HandyResponse) Bytes() []byte {
	data, err := io.ReadAll(h.resp.Body)
	if err != nil {
		return []byte{}
	}
	return data
}

// String возвращает тело ответа как строку
func (h *HandyResponse) String() string {
	data, err := io.ReadAll(h.resp.Body)
	if err != nil {
		return ""
	}
	return string(data)
}

// JSON декодирует тело ответа из JSON и сохраняет
// результат по адресу, на который указывает v
func (h *HandyResponse) JSON(v any) {
	if h.resp == nil || h.resp.Body == nil {
		h.err = errors.New("nil response or body")
		return
	}
	bodyBytes, err := io.ReadAll(h.resp.Body)
	if err != nil {
		h.err = err
		return
	}

	err = json.Unmarshal(bodyBytes, v)
	if err != nil {
		h.err = err
	}
}

// Err возвращает ошибку, которая возникла при выполнении запроса
// или обработке ответа
func (h *HandyResponse) Err() error {
	return h.err
}

func (h *HandyResponse) Close() error {
	if h.resp != nil {
		err := h.resp.Body.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func (h *Handy) URL(uri string) *Handy {
	h.uri = uri
	return h
}

// Client устанавливает HTTP-клиента
// вместо умолчательного http.DefaultClient
func (h *Handy) Client(client *http.Client) *Handy {
	h.client = client
	return h
}

// Header устанавливает значение заголовка
func (h *Handy) Header(key, value string) *Handy {
	if h.headers == nil {
		header := make(map[string]string)
		h.headers = header
	}
	h.headers[key] = value
	return h
}

// Param устанавливает значение URL-параметра
func (h *Handy) Param(key, value string) *Handy {
	if h.params == nil {
		params := url.Values{}
		params.Add(key, value)
		h.params = params
	} else {
		h.params.Add(key, value)
	}
	return h
}

// Form устанавливает данные, которые будут закодированы
// как application/x-www-form-urlencoded и отправлены в теле запроса
// с соответствующим content-type
func (h *Handy) Form(form map[string]string) *Handy {
	h.json = nil
	data := url.Values{}
	for key, value := range form {
		data.Add(key, value)
	}
	if h.headers == nil {
		h.headers = make(map[string]string)
	}
	h.form = data.Encode()
	h.headers["Content-Type"] = "application/x-www-form-urlencoded"
	return h
}

// JSON устанавливает данные, которые будут закодированы
// как application/json и отправлены в теле запроса
// с соответствующим content-type
func (h *Handy) JSON(v any) *Handy {
	h.form = ""
	b, err := json.Marshal(v)
	if err != nil {
		h.err = err
		return h
	}
	h.json = b
	if h.headers == nil {
		h.headers = make(map[string]string)
	}
	h.headers["Content-Type"] = "application/json"
	return h
}

// Get выполняет GET-запрос с настроенными ранее параметрами
func (h *Handy) Get() *HandyResponse {
	if h.err != nil {
		return &HandyResponse{
			StatusCode: 0,
			resp:       nil,
			err:        h.err,
		}
	}
	req, err := http.NewRequest(http.MethodGet, h.uri, nil)
	if err != nil {
		return &HandyResponse{
			StatusCode: 0,
			resp:       nil,
			err:        err,
		}
	}
	if h.headers != nil {
		for key, value := range h.headers {
			req.Header.Add(key, value)
		}
	}
	if h.params != nil {
		req.URL.RawQuery = h.params.Encode()
	}
	if h.client == nil {
		h.client = &http.Client{}
	}
	resp, err := h.client.Do(req)
	if err != nil {
		statusCode := 0
		if resp != nil {
			statusCode = resp.StatusCode
		}
		return &HandyResponse{
			StatusCode: statusCode,
			resp:       resp,
			err:        err,
		}
	} else {
		return &HandyResponse{
			StatusCode: resp.StatusCode,
			resp:       resp,
			err:        nil,
		}
	}
}

// Post выполняет POST-запрос с настроенными ранее параметрами
func (h *Handy) Post() *HandyResponse {
	if h.err != nil {
		return &HandyResponse{
			StatusCode: 0,
			resp:       nil,
			err:        h.err,
		}
	}
	var data io.Reader
	if h.form == "" && h.json == nil {
		data = nil
	} else if h.form != "" {
		data = strings.NewReader(h.form)
	} else {
		data = bytes.NewReader(h.json)
	}
	req, err := http.NewRequest(http.MethodPost, h.uri, data)
	if err != nil {
		return &HandyResponse{
			StatusCode: 0,
			resp:       nil,
			err:        err,
		}
	}
	if h.headers == nil {
		h.headers = make(map[string]string)
	}
	for key, value := range h.headers {
		req.Header.Add(key, value)
	}
	if h.params != nil {
		req.URL.RawQuery = h.params.Encode()
	}
	if h.client == nil {
		h.client = &http.Client{}
	}
	resp, err := h.client.Do(req)
	if err != nil {
		statusCode := 0
		if resp != nil {
			statusCode = resp.StatusCode
		}
		return &HandyResponse{
			StatusCode: statusCode,
			resp:       resp,
			err:        err,
		}
	}
	return &HandyResponse{
		StatusCode: resp.StatusCode,
		resp:       resp,
		err:        nil,
	}
}
