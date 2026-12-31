package apijson

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func Marshal(message proto.Message) ([]byte, error) {
	raw, err := (protojson.MarshalOptions{EmitUnpopulated: true}).Marshal(message)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	normalizeInt64(message.ProtoReflect().Descriptor(), value, true)
	return json.Marshal(value)
}

func normalizeInt64(descriptor protoreflect.MessageDescriptor, value any, toNumber bool) {
	object, ok := value.(map[string]any)
	if !ok {
		return
	}
	fields := descriptor.Fields()
	for i := 0; i < fields.Len(); i++ {
		field := fields.Get(i)
		name := field.JSONName()
		fieldValue, exists := object[name]
		if !exists {
			continue
		}
		if field.IsList() {
			items, ok := fieldValue.([]any)
			if !ok {
				continue
			}
			for index, item := range items {
				if field.Kind() == protoreflect.MessageKind || field.Kind() == protoreflect.GroupKind {
					normalizeInt64(field.Message(), item, toNumber)
				} else if isInt64(field) {
					if toNumber {
						if text, ok := item.(string); ok {
							items[index] = json.Number(text)
						}
					} else if number, ok := item.(json.Number); ok {
						items[index] = number.String()
					}
				}
			}
			continue
		}
		if field.Kind() == protoreflect.MessageKind || field.Kind() == protoreflect.GroupKind {
			normalizeInt64(field.Message(), fieldValue, toNumber)
		} else if isInt64(field) {
			if toNumber {
				if text, ok := fieldValue.(string); ok {
					object[name] = json.Number(text)
				}
			} else if number, ok := fieldValue.(json.Number); ok {
				object[name] = number.String()
			}
		}
	}
}

func ResponseEncoder(w http.ResponseWriter, _ *http.Request, value any) error {
	if message, ok := value.(proto.Message); ok {
		data, err := Marshal(message)
		if err != nil {
			return err
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, err = w.Write(data)
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, err = w.Write(data)
	return err
}

func ErrorEncoder(w http.ResponseWriter, _ *http.Request, err error) {
	status := kerrors.FromError(err)
	metadata := status.Metadata
	if metadata == nil {
		metadata = map[string]string{}
	}
	payload := struct {
		Code     int32             `json:"code"`
		Reason   string            `json:"reason"`
		Message  string            `json:"message"`
		Metadata map[string]string `json:"metadata"`
	}{Code: status.Code, Reason: status.Reason, Message: status.Message, Metadata: metadata}
	data, marshalErr := json.Marshal(payload)
	if marshalErr != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(int(status.Code))
	_, _ = w.Write(data)
}

func RequestDecoder(request *http.Request, target any) error {
	message, ok := target.(proto.Message)
	if !ok {
		return khttp.DefaultRequestDecoder(request, target)
	}
	data, err := io.ReadAll(request.Body)
	if err != nil {
		return kerrors.BadRequest("CODEC", err.Error())
	}
	request.Body = io.NopCloser(bytes.NewReader(data))
	if len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return kerrors.BadRequest("CODEC", err.Error())
	}
	normalizeInt64(message.ProtoReflect().Descriptor(), value, false)
	normalized, err := json.Marshal(value)
	if err != nil {
		return kerrors.BadRequest("CODEC", err.Error())
	}
	if err := (protojson.UnmarshalOptions{}).Unmarshal(normalized, message); err != nil {
		return kerrors.BadRequest("CODEC", err.Error())
	}
	return nil
}

func isInt64(field protoreflect.FieldDescriptor) bool {
	switch field.Kind() {
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return true
	default:
		return false
	}
}
