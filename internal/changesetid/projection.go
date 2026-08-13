package changesetid

import (
	"bytes"
	"errors"
	"io"

	"github.com/go-json-experiment/json/jsontext"
)

type projectionMode uint8

const (
	projectionRoot projectionMode = iota
	projectionNormal
	projectionMediaArray
	projectionMediaItem
)

func project(raw []byte) ([]byte, error) {
	d := jsontext.NewDecoder(bytes.NewReader(raw))
	var out bytes.Buffer
	e := jsontext.NewEncoder(&out)
	if err := projectValue(d, e, projectionRoot); err != nil {
		return nil, err
	}
	if _, err := d.ReadToken(); !errors.Is(err, io.EOF) {
		return nil, reject("projection", "invalid-shape")
	}
	return bytes.Clone(out.Bytes()), nil
}

func projectValue(d *jsontext.Decoder, e *jsontext.Encoder, mode projectionMode) error {
	tok, err := d.ReadToken()
	if err != nil {
		return reject("projection", "invalid-shape")
	}
	if mode == projectionMediaItem && tok.Kind() != jsontext.KindBeginObject {
		return reject("projection", "media-item-not-object")
	}
	switch tok.Kind() {
	case jsontext.KindBeginObject:
		if mode == projectionMediaArray {
			return reject("projection", "mediaImpacts-not-array")
		}
		if err := e.WriteToken(tok.Clone()); err != nil {
			return reject("projection", "invalid-shape")
		}
		for {
			name, err := d.ReadToken()
			if err != nil {
				return reject("projection", "invalid-shape")
			}
			if name.Kind() == jsontext.KindEndObject {
				if err := e.WriteToken(name.Clone()); err != nil {
					return reject("projection", "invalid-shape")
				}
				return nil
			}
			if name.Kind() != jsontext.KindString {
				return reject("projection", "invalid-shape")
			}
			key := name.Clone().String()
			drop := mode == projectionRoot && key == "changesetId" || mode == projectionMediaItem && key == "mimeHint"
			if drop {
				if _, err := d.ReadValue(); err != nil {
					return reject("projection", "invalid-shape")
				}
				continue
			}
			if err := e.WriteToken(name.Clone()); err != nil {
				return reject("projection", "invalid-shape")
			}
			next := projectionNormal
			if mode == projectionRoot && key == "mediaImpacts" {
				next = projectionMediaArray
			}
			if err := projectValue(d, e, next); err != nil {
				return err
			}
		}
	case jsontext.KindBeginArray:
		if mode == projectionRoot {
			return reject("projection", "root-not-object")
		}
		if err := e.WriteToken(tok.Clone()); err != nil {
			return reject("projection", "invalid-shape")
		}
		for {
			if d.PeekKind() == jsontext.KindEndArray {
				end, err := d.ReadToken()
				if err != nil || e.WriteToken(end.Clone()) != nil {
					return reject("projection", "invalid-shape")
				}
				return nil
			}
			next := projectionNormal
			if mode == projectionMediaArray {
				next = projectionMediaItem
			}
			if err := projectValue(d, e, next); err != nil {
				return err
			}
		}
	default:
		if mode == projectionRoot {
			return reject("projection", "root-not-object")
		}
		if mode == projectionMediaArray {
			return reject("projection", "mediaImpacts-not-array")
		}
		if err := e.WriteToken(tok.Clone()); err != nil {
			return reject("projection", "invalid-shape")
		}
		return nil
	}
}
