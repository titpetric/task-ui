package ask

import (
	"encoding/binary"
	"hash/fnv"
	"math"
	"strings"
	"unicode"
)

// Dims is the number of buckets in a hashed term vector.
const Dims = 256

// stop are the words a question and a document share without meaning, dropped from a vector.
var stop = map[string]bool{
	"the": true, "a": true, "an": true, "and": true, "or": true, "of": true, "to": true,
	"in": true, "is": true, "are": true, "how": true, "do": true, "does": true, "i": true,
	"it": true, "for": true, "on": true, "with": true, "this": true, "that": true,
	"what": true, "be": true, "by": true, "at": true, "as": true, "from": true, "we": true,
}

// Embed returns a unit-length hashed term vector of text: a retrieval key, not a meaning.
func Embed(text string) []byte {
	vec := make([]float64, Dims)
	for _, word := range Words(text) {
		if stop[word] || len(word) < 2 {
			continue
		}
		h := fnv.New32a()
		h.Write([]byte(word))
		vec[h.Sum32()%Dims]++
	}
	norm := 0.0
	for _, value := range vec {
		norm += value * value
	}
	if norm == 0 {
		return []byte{}
	}
	norm = math.Sqrt(norm)
	out := make([]byte, Dims*4)
	for i, value := range vec {
		binary.LittleEndian.PutUint32(out[i*4:], math.Float32bits(float32(value/norm)))
	}
	return out
}

// Cosine returns the similarity of two vectors of Embed, 0 where their lengths differ.
func Cosine(a, b []byte) float64 {
	if len(a) == 0 || len(a) != len(b) || len(a)%4 != 0 {
		return 0
	}
	sum := 0.0
	for i := 0; i < len(a); i += 4 {
		sum += float64(math.Float32frombits(binary.LittleEndian.Uint32(a[i:]))) *
			float64(math.Float32frombits(binary.LittleEndian.Uint32(b[i:])))
	}
	return sum
}

// Terms returns the words of text as retrieval keys: stemmed and without the stop words.
func Terms(text string) []string {
	words := Words(text)
	out := make([]string, 0, len(words))
	for _, word := range words {
		if stop[word] || len(word) < 2 {
			continue
		}
		out = append(out, Stem(word))
	}
	return out
}

// Stem returns the word with its plural, past and progressive endings dropped.
func Stem(word string) string {
	switch {
	case strings.HasSuffix(word, "ies") && len(word) > 4:
		return word[:len(word)-3] + "y"
	case strings.HasSuffix(word, "sses") && len(word) > 4:
		return word[:len(word)-2]
	case strings.HasSuffix(word, "s") && !strings.HasSuffix(word, "ss") && len(word) > 3:
		return word[:len(word)-1]
	case strings.HasSuffix(word, "ing") && len(word) > 5:
		return word[:len(word)-3]
	case strings.HasSuffix(word, "ed") && len(word) > 4:
		return word[:len(word)-2]
	}
	return word
}

// Words returns the lowercase words of text, a letter or digit starting each.
func Words(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}
