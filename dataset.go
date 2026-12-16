package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/viktoriaplakida-code/laba3/analyzer"
)

const maxDatasetSize = 1 << 20

type DatasetJSON struct {
	SchemaVersion int       `json:"schema_version"`
	VariantID     string    `json:"variant_id"`
	Subject       string    `json:"subject"`
	Count         int       `json:"count"`
	Pages         []int     `json:"pages"`
	Units         string    `json:"units"`
	Origin        string    `json:"origin"`
	ObtainedAt    time.Time `json:"obtained_at"`
	Seed          *int64    `json:"seed,omitempty"`
}

func MarshalDataset(dataset DatasetJSON) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(dataset); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func ReadDataset(path string) (DatasetJSON, error) {
	file, err := os.Open(path)
	if err != nil {
		return DatasetJSON{}, err
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxDatasetSize+1))
	if err != nil {
		return DatasetJSON{}, err
	}
	if len(data) > maxDatasetSize {
		return DatasetJSON{}, errors.New("розмір JSON перевищує 1 MiB")
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var dataset DatasetJSON
	if err := decoder.Decode(&dataset); err != nil {
		return DatasetJSON{}, err
	}
	var extra json.RawMessage
	err = decoder.Decode(&extra)
	if err != io.EOF {
		if err == nil {
			return DatasetJSON{}, errors.New("JSON містить другий документ")
		}
		return DatasetJSON{}, fmt.Errorf("після JSON є сторонній текст: %w", err)
	}
	if err := ValidateDataset(dataset); err != nil {
		return DatasetJSON{}, err
	}
	dataset.Subject = strings.TrimSpace(dataset.Subject)
	return dataset, nil
}

func ValidateDataset(dataset DatasetJSON) error {
	if dataset.SchemaVersion != 1 {
		return errors.New("непідтримувана версія схеми")
	}
	if dataset.VariantID != "27" {
		return errors.New("чужий або невідомий ідентифікатор варіанта")
	}
	subject := strings.TrimSpace(dataset.Subject)
	if subject == "" {
		return errors.New("порожній предметний параметр")
	}
	if utf8.RuneCountInString(subject) > 100 {
		return errors.New("предметний параметр довший за 100 символів")
	}
	if len(dataset.Pages) < 5 || len(dataset.Pages) > 100 {
		return errors.New("кількість значень має бути від 5 до 100")
	}
	if dataset.Count != len(dataset.Pages) {
		return errors.New("поле count не збігається з кількістю pages")
	}
	if dataset.Units != "сторінок" {
		return errors.New("одиниці вимірювання повинні бути \"сторінок\"")
	}
	if dataset.Origin != "generator" {
		return errors.New("походження набору повинно бути \"generator\"")
	}
	if dataset.ObtainedAt.IsZero() {
		return errors.New("некоректний час отримання набору")
	}
	_, err := analyzer.NewBookDataset(subject, dataset.Pages)
	return err
}

func WriteNewFile(path string, data []byte) (err error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return err
	}
	cleanup := true
	defer func() {
		if cleanup {
			removeErr := os.Remove(path)
			if removeErr != nil && !os.IsNotExist(removeErr) {
				err = fmt.Errorf("%w; додатково не вдалося прибрати неповний файл %q: %v", err, path, removeErr)
			}
		}
	}()
	written, writeErr := file.Write(data)
	if writeErr != nil {
		_ = file.Close()
		return writeErr
	}
	if written != len(data) {
		_ = file.Close()
		return io.ErrShortWrite
	}
	if err = file.Close(); err != nil {
		return err
	}
	cleanup = false
	return nil
}
