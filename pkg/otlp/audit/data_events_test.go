package otlpaudit

import (
	"errors"
	"maps"
	"testing"

	"go.opentelemetry.io/collector/pdata/plog"
)

func TestNewDataEvents(t *testing.T) {
	metadata := EventMetadata{UserInitiatorIDKey: "user", TenantIDKey: "tenant", EventCorrelationIDKey: "correlation"}

	tests := []struct {
		name   string
		create func(EventMetadata, string, string) (plog.Logs, error)
		want   map[string]string
	}{
		{"create", func(m EventMetadata, id, typ string) (plog.Logs, error) {
			return NewDataCreateEvent(m, id, typ, "value")
		}, map[string]string{EventTypeKey: "dataCreate", ValueKey: "value"}},
		{"read", func(m EventMetadata, id, typ string) (plog.Logs, error) {
			return NewDataReadEvent(m, id, typ, "channel", "web", "value")
		}, map[string]string{EventTypeKey: "dataRead", ChannelIDKey: "channel", ChannelTypeKey: "web", ValueKey: "value"}},
		{"update", func(m EventMetadata, id, typ string) (plog.Logs, error) {
			return NewDataUpdateEvent(m, id, typ, "old", "new")
		}, map[string]string{EventTypeKey: "dataUpdate", OldValueKey: "old", NewValueKey: "new"}},
		{"delete", func(m EventMetadata, id, typ string) (plog.Logs, error) {
			return NewDataDeleteEvent(m, id, typ, "value")
		}, map[string]string{EventTypeKey: "dataDelete", ValueKey: "value"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs, err := tt.create(metadata, "object", "CUSTOM")
			if err != nil {
				t.Fatal(err)
			}

			record := logs.ResourceLogs().At(0).ScopeLogs().At(0).LogRecords().At(0)

			want := map[string]string{ObjectIDKey: "object", ObjectTypeKey: "CUSTOM", UserInitiatorIDKey: "user", TenantIDKey: "tenant", EventCorrelationIDKey: "correlation"}
			maps.Copy(want, tt.want)

			if record.Attributes().Len() != len(want) {
				t.Fatalf("unexpected attributes: %v", record.Attributes().AsRaw())
			}

			for key, value := range want {
				got, ok := record.Attributes().Get(key)
				if !ok || got.Str() != value {
					t.Errorf("attribute %s missing or differs from %q", key, value)
				}
			}

			for _, invalid := range []struct {
				name     string
				metadata EventMetadata
				id, typ  string
			}{
				{"object ID", metadata, "", "CUSTOM"}, {"object type", metadata, "object", ""},
				{"metadata", nil, "object", "CUSTOM"},
				{"user", EventMetadata{TenantIDKey: "tenant"}, "object", "CUSTOM"},
				{"tenant", EventMetadata{UserInitiatorIDKey: "user"}, "object", "CUSTOM"},
			} {
				t.Run("missing "+invalid.name, func(t *testing.T) {
					_, err := tt.create(invalid.metadata, invalid.id, invalid.typ)
					if !errors.Is(err, errEventCreation) {
						t.Fatalf("error = %v, want event creation error", err)
					}
				})
			}
		})
	}
}

func TestNewDataReadEventRequiresChannel(t *testing.T) {
	metadata := EventMetadata{UserInitiatorIDKey: "user", TenantIDKey: "tenant"}
	for _, channel := range []struct{ id, typ string }{{"", "web"}, {"channel", ""}} {
		_, err := NewDataReadEvent(metadata, "object", "CUSTOM", channel.id, channel.typ, nil)
		if !errors.Is(err, errEventCreation) {
			t.Fatalf("error = %v, want event creation error", err)
		}
	}
}

func TestNewDataEventsWithOptionalValues(t *testing.T) {
	metadata := EventMetadata{UserInitiatorIDKey: "user", TenantIDKey: "tenant"}

	constructors := []func() (plog.Logs, error){
		func() (plog.Logs, error) { return NewDataCreateEvent(metadata, "object", "CUSTOM", nil) },
		func() (plog.Logs, error) {
			return NewDataReadEvent(metadata, "object", "CUSTOM", "channel", "web", nil)
		},
		func() (plog.Logs, error) { return NewDataUpdateEvent(metadata, "object", "CUSTOM", nil, nil) },
		func() (plog.Logs, error) { return NewDataDeleteEvent(metadata, "object", "CUSTOM", nil) },
	}
	for _, create := range constructors {
		logs, err := create()
		if err != nil {
			t.Fatal(err)
		}

		attrs := logs.ResourceLogs().At(0).ScopeLogs().At(0).LogRecords().At(0).Attributes()
		for _, key := range []string{ValueKey, OldValueKey, NewValueKey} {
			if _, ok := attrs.Get(key); ok {
				t.Errorf("optional attribute %s should be absent", key)
			}
		}
	}
}
