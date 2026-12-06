package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDeclarationListSort_ReceiversFirst(t *testing.T) {

	dl := DeclarationList{
		&Declaration{
			Kind:      FuncKind,
			Name:      "Zulu",
			Receiver:  "",
			Signature: "Zulu() string",
		},
		&Declaration{
			Kind:      FuncKind,
			Name:      "Alpha",
			Receiver:  "Ref",
			Signature: "Alpha() string",
		},
		&Declaration{
			Kind:      FuncKind,
			Name:      "Beta",
			Receiver:  "",
			Signature: "Beta() string",
		},
	}

	dl.Sort()

	assert.Len(t, dl, 3)

	assert.Empty(t, dl[0].Receiver, "First func should have no receiver")
	assert.Empty(t, dl[1].Receiver, "Second func should have no receiver")
	assert.NotEmpty(t, dl[2].Receiver, "Third func should have a receiver")
}

func TestDeclarationListSort_Stable(t *testing.T) {

	makeDecl := func(name, receiver string) *Declaration {
		return &Declaration{
			Kind:      FuncKind,
			Name:      name,
			Receiver:  receiver,
			Signature: name + "() string",
		}
	}

	original := DeclarationList{
		makeDecl("String", "Ref"),
		makeDecl("Equal", "Declaration"),
		makeDecl("GetNames", "Declaration"),
		makeDecl("Find", ""),
		makeDecl("Walk", ""),
	}

	for i := 0; i < 5; i++ {
		dl := make(DeclarationList, len(original))
		copy(dl, original)
		dl.Sort()

		expectedOrder := []struct {
			name     string
			receiver string
		}{
			{"Find", ""},
			{"Walk", ""},
			{"Equal", "Declaration"},
			{"GetNames", "Declaration"},
			{"String", "Ref"},
		}

		for j, exp := range expectedOrder {
			assert.Equal(t, exp.name, dl[j].Name, "Iteration %d, position %d name mismatch", i, j)
			assert.Equal(t, exp.receiver, dl[j].Receiver, "Iteration %d, position %d receiver mismatch", i, j)
		}
	}
}
