package chainwatch

import (
    "context"
    "testing"
)

func TestRecordReorgRequiresDatabase(t *testing.T) {
    if err := RecordReorg(context.Background(), nil, 1, make([]byte, 32), 0); err == nil { t.Fatal("expected nil database error") }
}

func TestRecordReorgRejectsInvalidIdentity(t *testing.T) {
    if err := RecordReorg(context.Background(), nil, 1, []byte{1}, 0); err == nil { t.Fatal("expected invalid identity error") }
}
