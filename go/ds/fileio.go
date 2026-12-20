package ds

import (
	"encoding/gob"
	"encoding/json"
	"io"
	"os"
)

func writeFile(path string, encode func(io.Writer) error) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	err = encode(f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func readFile(path string, decode func(io.Reader) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	err = decode(f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

// SaveBinaryFile записывает последовательность в бинарный файл Gob.
func SaveBinaryFile[T any](path string, values []T) error {
	return writeFile(path, func(w io.Writer) error {
		return gob.NewEncoder(w).Encode(values)
	})
}

// LoadBinaryFile декодирует данные до изменения объекта.
func LoadBinaryFile[T any](path string, insert func(T)) error {
	var values []T
	err := readFile(path, func(r io.Reader) error {
		return gob.NewDecoder(r).Decode(&values)
	})
	if err != nil {
		return err
	}
	for _, v := range values {
		insert(v)
	}
	return nil
}

func SaveTextFile[T any](path string, values []T) error {
	return writeFile(path, func(w io.Writer) error {
		return json.NewEncoder(w).Encode(values)
	})
}

func LoadTextFile[T any](path string, insert func(T)) error {
	var values []T
	err := readFile(path, func(r io.Reader) error {
		return json.NewDecoder(r).Decode(&values)
	})
	if err != nil {
		return err
	}
	for _, v := range values {
		insert(v)
	}
	return nil
}

// Таблица с цепочками: сохраняются все пары ключ — значение.
func SaveBinaryEntriesFile[V any](path string, each func(func(string, V))) error {
	var entries []Entry[V]
	each(func(k string, v V) { entries = append(entries, Entry[V]{k, v}) })
	return SaveBinaryFile(path, entries)
}

func LoadBinaryEntriesFile[V any](path string, put func(string, V)) error {
	return LoadBinaryFile(path, func(e Entry[V]) { put(e.Key, e.Value) })
}

func SaveTextEntriesFile[V any](path string, each func(func(string, V))) error {
	var entries []Entry[V]
	each(func(k string, v V) { entries = append(entries, Entry[V]{k, v}) })
	return SaveTextFile(path, entries)
}

func LoadTextEntriesFile[V any](path string, put func(string, V)) error {
	return LoadTextFile(path, func(e Entry[V]) { put(e.Key, e.Value) })
}

// Открытая адресация: сохраняются пары и параметры таблицы.
func SaveOpenBinaryFile[V any](path string, table *OpenTable[V]) error {
	return writeFile(path, func(w io.Writer) error { return SaveBinaryTable(w, table) })
}

func LoadOpenBinaryFile[V any](path string) (*OpenTable[V], error) {
	var table *OpenTable[V]
	err := readFile(path, func(r io.Reader) error {
		var e error
		table, e = LoadBinaryTable[V](r)
		return e
	})
	return table, err
}

func SaveOpenTextFile[V any](path string, table *OpenTable[V]) error {
	return writeFile(path, func(w io.Writer) error { return SaveOpenText(w, table) })
}

func LoadOpenTextFile[V any](path string) (*OpenTable[V], error) {
	var table *OpenTable[V]
	err := readFile(path, func(r io.Reader) error {
		var e error
		table, e = LoadOpenText[V](r)
		return e
	})
	return table, err
}
