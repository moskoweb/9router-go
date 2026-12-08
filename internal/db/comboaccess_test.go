package db

import "testing"

func TestComboAccess_EmptyMeansAllowAll(t *testing.T) {
	repo := openEphemeralSchemaDB(t)

	got, err := repo.GetAllowedCombos("key-without-allowlist")
	if err != nil {
		t.Fatalf("GetAllowedCombos: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected an empty allowlist for an unconfigured key, got %v", got)
	}

	if err := repo.SetAllowedCombos("key-1", []string{"combo-a"}); err != nil {
		t.Fatalf("SetAllowedCombos: %v", err)
	}
	if err := repo.SetAllowedCombos("key-1", nil); err != nil {
		t.Fatalf("SetAllowedCombos (clear): %v", err)
	}
	got, err = repo.GetAllowedCombos("key-1")
	if err != nil {
		t.Fatalf("GetAllowedCombos after clear: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("clearing must leave an empty allowlist, got %v", got)
	}
}

func TestComboAccess_SetAllowedCombosReplacesAndDedupes(t *testing.T) {
	repo := openEphemeralSchemaDB(t)

	if err := repo.SetAllowedCombos("key-1", []string{"a", "b", "c"}); err != nil {
		t.Fatalf("first set: %v", err)
	}
	if err := repo.SetAllowedCombos("key-1", []string{"c", "c", " ", "d"}); err != nil {
		t.Fatalf("second set: %v", err)
	}

	got, err := repo.GetAllowedCombos("key-1")
	if err != nil {
		t.Fatalf("GetAllowedCombos: %v", err)
	}
	want := []string{"c", "d"}
	if len(got) != len(want) {
		t.Fatalf("expected full replace to leave %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("position %d: want %q, got %q", i, want[i], got[i])
		}
	}
}

func TestComboAccess_IsolatedPerKey(t *testing.T) {
	repo := openEphemeralSchemaDB(t)

	if err := repo.SetAllowedCombos("key-1", []string{"combo-a"}); err != nil {
		t.Fatalf("set key-1: %v", err)
	}

	other, err := repo.GetAllowedCombos("key-2")
	if err != nil {
		t.Fatalf("GetAllowedCombos key-2: %v", err)
	}
	if len(other) != 0 {
		t.Errorf("one key's allowlist must not leak to another, got %v", other)
	}
}

func TestComboAccess_GetAllowedCombosForKeys(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T, r *Repo)
		ids   []string
		want  map[string][]string
	}{
		{
			name:  "no ids",
			setup: func(*testing.T, *Repo) {},
			ids:   nil,
			want:  map[string][]string{},
		},
		{
			name: "every requested key is present",
			setup: func(t *testing.T, r *Repo) {
				if err := r.SetAllowedCombos("key-1", []string{"b", "a"}); err != nil {
					t.Fatalf("set key-1: %v", err)
				}
			},
			ids: []string{"key-1", "key-2"},
			want: map[string][]string{
				"key-1": {"a", "b"},
				"key-2": {},
			},
		},
		{
			name:  "duplicate ids collapse",
			setup: func(*testing.T, *Repo) {},
			ids:   []string{"key-1", "key-1"},
			want:  map[string][]string{"key-1": {}},
		},
		{
			name:  "blank ids ignored",
			setup: func(*testing.T, *Repo) {},
			ids:   []string{"", "key-1"},
			want:  map[string][]string{"key-1": {}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := openEphemeralSchemaDB(t)
			tt.setup(t, repo)

			got, err := repo.GetAllowedCombosForKeys(tt.ids)
			if err != nil {
				t.Fatalf("GetAllowedCombosForKeys: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("want %d keys, got %v", len(tt.want), got)
			}
			for id, wantCombos := range tt.want {
				gotCombos, ok := got[id]
				if !ok {
					t.Errorf("key %q missing from result", id)
					continue
				}
				if len(gotCombos) != len(wantCombos) {
					t.Errorf("key %q: want %v, got %v", id, wantCombos, gotCombos)
					continue
				}
				for i := range wantCombos {
					if gotCombos[i] != wantCombos[i] {
						t.Errorf("key %q position %d: want %q, got %q", id, i, wantCombos[i], gotCombos[i])
					}
				}
			}
		})
	}
}

func TestComboAccess_AgreesWithSingleKeyRead(t *testing.T) {
	repo := openEphemeralSchemaDB(t)

	if err := repo.SetAllowedCombos("key-1", []string{"a", "b"}); err != nil {
		t.Fatalf("set: %v", err)
	}

	batch, err := repo.GetAllowedCombosForKeys([]string{"key-1"})
	if err != nil {
		t.Fatalf("batch: %v", err)
	}
	single, err := repo.GetAllowedCombos("key-1")
	if err != nil {
		t.Fatalf("single: %v", err)
	}
	if len(batch["key-1"]) != len(single) {
		t.Fatalf("batch %v disagrees with single %v", batch["key-1"], single)
	}
	for i := range single {
		if batch["key-1"][i] != single[i] {
			t.Errorf("position %d: batch %q, single %q", i, batch["key-1"][i], single[i])
		}
	}
}

func TestComboAccess_NilRepoAndEmptyIDDegrade(t *testing.T) {
	var nilRepo *Repo

	got, err := nilRepo.GetAllowedCombos("key-1")
	if err != nil {
		t.Errorf("nil repo must not error, got %v", err)
	}
	if len(got) != 0 {
		t.Errorf("nil repo must allow all, got %v", got)
	}

	repo := openEphemeralSchemaDB(t)
	if err := repo.SetAllowedCombos("", []string{"a"}); err == nil {
		t.Error("an empty apiKey id must be rejected, not silently stored")
	}
}

func TestComboAccess_TableExistsOnFreshSchema(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if !repo.HasAllowedCombosTable() {
		t.Fatal("EnsureCoreSchema must create api_key_combo_access")
	}
}
