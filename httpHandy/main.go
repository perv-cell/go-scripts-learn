package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"time"
)

// -----------------------------------------------------------------------------------------------------
// удобный тип для http запросов Handy и ответов HandyResponse
// ----------------------------------------------------------------------------------------------------
type Handy struct {
	client     *http.Client
	uri        string
	headers    map[string]string
	params     url.Values
	jsonOrForm []byte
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
	err := json.NewDecoder(h.resp.Body).Decode(v)
	if err != nil {
		h.err = err
	}
}

// Err возвращает ошибку, которая возникла при выполнении запроса
// или обработке ответа
func (h *HandyResponse) Err() error {
	return h.err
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
	params := url.Values{}
	if h.params == nil {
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
	data := url.Values{}
	for key, value := range form {
		data.Add(key, value)
	}
	h.jsonOrForm = []byte(data.Encode())
	h.headers["Content-Type"] = "application/x-www-form-urlencoded"
	return h
}

// JSON устанавливает данные, которые будут закодированы
// как application/json и отправлены в теле запроса
// с соответствующим content-type
func (h *Handy) JSON(v any) *Handy {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	h.jsonOrForm = b
	h.headers["Content-Type"] = "application/json"
	return h
}

// Get выполняет GET-запрос с настроенными ранее параметрами
func (h *Handy) Get() *HandyResponse {
	req, err := http.NewRequest(http.MethodGet, h.uri, nil)
	if err != nil {
		return nil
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
		return &HandyResponse{
			StatusCode: resp.StatusCode,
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
	req, err := http.NewRequest(http.MethodPost, h.uri, bytes.NewReader(h.jsonOrForm))
	if err != nil {
		return &HandyResponse{
			resp: nil,
			err:  err,
		}
	}
	if h.headers == nil {
		return &HandyResponse{
			resp: nil,
			err:  err,
		}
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
		return &HandyResponse{
			StatusCode: resp.StatusCode,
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

// -----------------------------------------------------------------------------------------------------
// удобный и безопасные get запрос с параметрами и заголовками
// ----------------------------------------------------------------------------------------------------
type StatusErr struct {
	Code   int
	Status string
}

func (e StatusErr) Error() string {
	return "invalid response status: " + e.Status
}

func httpGet(uri string, headers map[string]string, params map[string]string, timeout int) (map[string]any, error) {
	client := &http.Client{Timeout: time.Duration(timeout) * time.Millisecond}
	req, err := http.NewRequest(http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}
	values := url.Values{}
	for key, value := range params {
		values.Add(key, value)
	}
	req.URL.RawQuery = values.Encode()
	for key, val := range headers {
		req.Header.Add(key, val)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var data map[string]any
	if resp.StatusCode/100 == 2 {
		err := json.Unmarshal(body, &data)
		if err != nil {
			return nil, err
		}
	} else if resp.StatusCode/100 != 2 {
		return nil, StatusErr{Code: resp.StatusCode, Status: resp.Status}
	}
	return data, nil
}
