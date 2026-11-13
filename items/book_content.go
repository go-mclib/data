package items

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf16"

	"github.com/go-mclib/nbt"
	ns "github.com/go-mclib/protocol/javaproto/wire"
)

const (
	// writableBookMaxPages is WritableBookContent.MAX_PAGES.
	writableBookMaxPages = 100
	// writableBookPageLength is WritableBookContent.PAGE_EDIT_LENGTH.
	writableBookPageLength = 1024
	// writtenBookTitleLength is WrittenBookContent.TITLE_MAX_LENGTH.
	writtenBookTitleLength = 32
	// writtenBookPageLength is WrittenBookContent.PAGE_LENGTH.
	writtenBookPageLength = 32767
	// writtenBookMaxGeneration is WrittenBookContent.MAX_GENERATION.
	writtenBookMaxGeneration = 3
)

// filterable is Filterable<T>: a raw value and its optional filtered form.
type filterable[T any] struct {
	raw      T
	filtered *T
}

// filterableToNBT is Filterable.codec's encoder: always the full
// {raw, filtered?} form.
func filterableToNBT[T any](f filterable[T], encode func(T) nbt.Tag) nbt.Compound {
	out := nbt.Compound{"raw": encode(f.raw)}
	if f.filtered != nil {
		out["filtered"] = encode(*f.filtered)
	}
	return out
}

// filterableFromNBT is Filterable.codec's decoder (Codec.withAlternative):
// the full {raw, filtered?} form, else the bare value as a pass-through.
func filterableFromNBT[T any](value nbt.Tag, decode func(nbt.Tag) (T, error)) (filterable[T], error) {
	full, fullErr := func() (filterable[T], error) {
		compound, ok := value.(nbt.Compound)
		if !ok {
			return filterable[T]{}, fmt.Errorf("Not a map: %s", nbt.ToString(value))
		}
		rawTag, ok := compound["raw"]
		if !ok {
			return filterable[T]{}, fmt.Errorf("No key raw in MapLike[%s]", nbt.ToString(compound))
		}
		raw, err := decode(rawTag)
		if err != nil {
			return filterable[T]{}, err
		}
		f := filterable[T]{raw: raw}
		if filteredTag, ok := compound["filtered"]; ok {
			filtered, err := decode(filteredTag)
			if err != nil {
				return filterable[T]{}, err
			}
			f.filtered = &filtered
		}
		return f, nil
	}()
	if fullErr == nil {
		return full, nil
	}
	raw, simpleErr := decode(value)
	if simpleErr != nil {
		return filterable[T]{}, fmt.Errorf("Failed to parse either. First: %v; Second: %v", fullErr, simpleErr)
	}
	return filterable[T]{raw: raw}, nil
}

// readFilterable is Filterable.streamCodec's decoder: the raw value and an
// optional filtered one.
func readFilterable[T any](r *ns.PacketBuffer, read func(*ns.PacketBuffer) (T, error)) (filterable[T], error) {
	raw, err := read(r)
	if err != nil {
		return filterable[T]{}, err
	}
	f := filterable[T]{raw: raw}
	present, err := r.ReadBool()
	if err != nil {
		return filterable[T]{}, err
	}
	if present {
		filtered, err := read(r)
		if err != nil {
			return filterable[T]{}, err
		}
		f.filtered = &filtered
	}
	return f, nil
}

// writeFilterable is Filterable.streamCodec's encoder.
func writeFilterable[T any](w *ns.PacketBuffer, f filterable[T], write func(*ns.PacketBuffer, T) error) error {
	if err := write(w, f.raw); err != nil {
		return err
	}
	w.WriteBool(f.filtered != nil)
	if f.filtered != nil {
		return write(w, *f.filtered)
	}
	return nil
}

func stringTag(s string) nbt.Tag { return nbt.String(s) }

func componentTag(tag nbt.Tag) nbt.Tag { return tag }

func writeString(w *ns.PacketBuffer, s string) error { return w.WriteString(ns.String(s)) }

func writeComponent(w *ns.PacketBuffer, tag nbt.Tag) error { return w.WriteNBT(tag) }

// stringReader is ByteBufCodecs.stringUtf8(maxLength).
func stringReader(maxLength int) func(*ns.PacketBuffer) (string, error) {
	return func(r *ns.PacketBuffer) (string, error) {
		s, err := r.ReadString(maxLength)
		return string(s), err
	}
}

// boundedString is Codec.string(0, maxLength) through NbtOps.
func boundedString(maxLength int) func(nbt.Tag) (string, error) {
	return func(value nbt.Tag) (string, error) {
		s, ok := value.(nbt.String)
		if !ok {
			return "", errors.New("Not a string")
		}
		if err := validateStringLength(string(s), maxLength); err != nil {
			return "", err
		}
		return string(s), nil
	}
}

// componentNBT decodes a component with ComponentSerialization.CODEC and
// returns its re-encoded NBT, so equal components share one form (plain
// text collapses to a string).
func componentNBT(value nbt.Tag) (nbt.Tag, ns.TextComponent, error) {
	var component ns.TextComponent
	if err := component.UnmarshalNBT(value); err != nil {
		return nil, component, err
	}
	tag, err := component.MarshalNBT()
	return tag, component, err
}

// readComponent is ComponentSerialization.STREAM_CODEC's decoder.
func readComponent(r *ns.PacketBuffer) (nbt.Tag, error) {
	tag, err := r.ReadNBT()
	if err != nil {
		return nil, err
	}
	tag, _, err = componentNBT(tag)
	return tag, err
}

// writtenPageFromNBT is WrittenBookContent.CONTENT_CODEC
// (ComponentSerialization.flatRestrictedCodec(PAGE_LENGTH)).
func writtenPageFromNBT(value nbt.Tag) (nbt.Tag, error) {
	tag, component, err := componentNBT(value)
	if err != nil {
		return nil, err
	}
	if WrittenPageTooLarge(component) {
		return nil, fmt.Errorf("Component was too large: greater than max size %d", writtenBookPageLength)
	}
	return tag, nil
}

// WrittenPageTooLarge is WrittenBookContent.isPageTooLarge: the component's
// JSON encoding is longer than PAGE_LENGTH characters
// (GsonHelper.encodesLongerThan).
func WrittenPageTooLarge(component ns.TextComponent) bool {
	encoded, err := json.Marshal(component)
	if err != nil {
		return false
	}
	// Gson does not escape HTML characters: re-encode without Go's escaping
	var value any
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return false
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return false
	}
	return len(utf16.Encode([]rune(string(bytes.TrimSuffix(out.Bytes(), []byte("\n")))))) > writtenBookPageLength
}

// writableBookContent is WritableBookContent.
type writableBookContent struct {
	pages []filterable[string]
}

// readWritableBook is WritableBookContent.STREAM_CODEC's decoder.
func readWritableBook(r *ns.PacketBuffer) (writableBookContent, error) {
	count, err := r.ReadVarInt()
	if err != nil {
		return writableBookContent{}, err
	}
	if count < 0 || count > writableBookMaxPages {
		return writableBookContent{}, fmt.Errorf("%d elements exceeded max size of: %d", count, writableBookMaxPages)
	}
	book := writableBookContent{pages: make([]filterable[string], 0, int(count))}
	for range int(count) {
		page, err := readFilterable(r, stringReader(writableBookPageLength))
		if err != nil {
			return writableBookContent{}, err
		}
		book.pages = append(book.pages, page)
	}
	return book, nil
}

// write is WritableBookContent.STREAM_CODEC's encoder.
func (b writableBookContent) write(w *ns.PacketBuffer) error {
	w.WriteVarInt(ns.VarInt(len(b.pages)))
	for _, page := range b.pages {
		if err := writeFilterable(w, page, writeString); err != nil {
			return err
		}
	}
	return nil
}

// toNBT is WritableBookContent.CODEC's encoder: pages are omitted when empty.
func (b writableBookContent) toNBT() nbt.Compound {
	out := nbt.Compound{}
	if len(b.pages) > 0 {
		pages := make([]nbt.Tag, len(b.pages))
		for i, page := range b.pages {
			pages[i] = filterableToNBT(page, stringTag)
		}
		out["pages"] = nbt.NewList(pages...)
	}
	return out
}

// writableBookFromNBT is WritableBookContent.CODEC's decoder.
func writableBookFromNBT(value nbt.Tag) (writableBookContent, error) {
	compound, ok := value.(nbt.Compound)
	if !ok {
		return writableBookContent{}, fmt.Errorf("Not a map: %s", nbt.ToString(value))
	}
	var book writableBookContent
	if pagesTag, ok := compound["pages"]; ok {
		pages, err := listValues(pagesTag)
		if err != nil {
			return writableBookContent{}, err
		}
		if len(pages) > writableBookMaxPages {
			return writableBookContent{}, fmt.Errorf("List is too long: %d, expected range [0-%d]", len(pages), writableBookMaxPages)
		}
		for _, pageTag := range pages {
			page, err := filterableFromNBT(pageTag, boundedString(writableBookPageLength))
			if err != nil {
				return writableBookContent{}, err
			}
			book.pages = append(book.pages, page)
		}
	}
	return book, nil
}

// writtenBookContent is WrittenBookContent; pages hold components in their
// ComponentSerialization.CODEC NBT form.
type writtenBookContent struct {
	title      filterable[string]
	author     string
	generation int32
	pages      []filterable[nbt.Tag]
	resolved   bool
}

// readWrittenBook is WrittenBookContent.STREAM_CODEC's decoder.
func readWrittenBook(r *ns.PacketBuffer) (writtenBookContent, error) {
	var book writtenBookContent
	var err error
	if book.title, err = readFilterable(r, stringReader(writtenBookTitleLength)); err != nil {
		return writtenBookContent{}, err
	}
	if book.author, err = stringReader(32767)(r); err != nil {
		return writtenBookContent{}, err
	}
	generation, err := r.ReadVarInt()
	if err != nil {
		return writtenBookContent{}, err
	}
	if generation < 0 || generation > writtenBookMaxGeneration {
		return writtenBookContent{}, fmt.Errorf("Generation was %d, but must be between 0 and %d", generation, writtenBookMaxGeneration)
	}
	book.generation = int32(generation)
	count, err := r.ReadVarInt()
	if err != nil {
		return writtenBookContent{}, err
	}
	if count < 0 {
		return writtenBookContent{}, fmt.Errorf("negative list count %d", count)
	}
	book.pages = make([]filterable[nbt.Tag], 0, min(int(count), maxPrealloc))
	for range int(count) {
		page, err := readFilterable(r, readComponent)
		if err != nil {
			return writtenBookContent{}, err
		}
		book.pages = append(book.pages, page)
	}
	resolved, err := r.ReadBool()
	if err != nil {
		return writtenBookContent{}, err
	}
	book.resolved = bool(resolved)
	return book, nil
}

// write is WrittenBookContent.STREAM_CODEC's encoder.
func (b writtenBookContent) write(w *ns.PacketBuffer) error {
	if err := writeFilterable(w, b.title, writeString); err != nil {
		return err
	}
	w.WriteString(ns.String(b.author))
	w.WriteVarInt(ns.VarInt(b.generation))
	w.WriteVarInt(ns.VarInt(len(b.pages)))
	for _, page := range b.pages {
		if err := writeFilterable(w, page, writeComponent); err != nil {
			return err
		}
	}
	return w.WriteBool(ns.Boolean(b.resolved))
}

// toNBT is WrittenBookContent.CODEC's encoder: generation, pages and
// resolved are omitted at their defaults.
func (b writtenBookContent) toNBT() nbt.Compound {
	out := nbt.Compound{"title": filterableToNBT(b.title, stringTag), "author": nbt.String(b.author)}
	if b.generation != 0 {
		out["generation"] = nbt.Int(b.generation)
	}
	if len(b.pages) > 0 {
		pages := make([]nbt.Tag, len(b.pages))
		for i, page := range b.pages {
			pages[i] = filterableToNBT(page, componentTag)
		}
		out["pages"] = nbt.NewList(pages...)
	}
	if b.resolved {
		out["resolved"] = nbt.Byte(1)
	}
	return out
}

// writtenBookFromNBT is WrittenBookContent.CODEC's decoder.
func writtenBookFromNBT(value nbt.Tag) (writtenBookContent, error) {
	compound, ok := value.(nbt.Compound)
	if !ok {
		return writtenBookContent{}, fmt.Errorf("Not a map: %s", nbt.ToString(value))
	}
	var book writtenBookContent
	titleTag, ok := compound["title"]
	if !ok {
		return writtenBookContent{}, fmt.Errorf("No key title in MapLike[%s]", nbt.ToString(compound))
	}
	var err error
	if book.title, err = filterableFromNBT(titleTag, boundedString(writtenBookTitleLength)); err != nil {
		return writtenBookContent{}, err
	}
	authorTag, ok := compound["author"]
	if !ok {
		return writtenBookContent{}, fmt.Errorf("No key author in MapLike[%s]", nbt.ToString(compound))
	}
	author, ok := authorTag.(nbt.String)
	if !ok {
		return writtenBookContent{}, errors.New("Not a string")
	}
	book.author = string(author)
	if generationTag, ok := compound["generation"]; ok {
		if book.generation, err = codecInt(generationTag); err != nil {
			return writtenBookContent{}, err
		}
		if msg := intRange(0, writtenBookMaxGeneration)(book.generation); msg != "" {
			return writtenBookContent{}, errors.New(msg)
		}
	}
	if pagesTag, ok := compound["pages"]; ok {
		pages, err := listValues(pagesTag)
		if err != nil {
			return writtenBookContent{}, err
		}
		for _, pageTag := range pages {
			page, err := filterableFromNBT(pageTag, writtenPageFromNBT)
			if err != nil {
				return writtenBookContent{}, err
			}
			book.pages = append(book.pages, page)
		}
	}
	if resolvedTag, ok := compound["resolved"]; ok {
		resolved, ok := nbt.NumericDouble(resolvedTag)
		if !ok {
			return writtenBookContent{}, errors.New("Not a number")
		}
		book.resolved = resolved != 0
	}
	return book, nil
}

// listValues is NbtOps.getList: the elements of any collection tag.
func listValues(value nbt.Tag) ([]nbt.Tag, error) {
	switch value := value.(type) {
	case nbt.List:
		return value.Values(), nil
	case nbt.ByteArray:
		out := make([]nbt.Tag, len(value))
		for i, v := range value {
			out[i] = nbt.Byte(v)
		}
		return out, nil
	case nbt.IntArray:
		out := make([]nbt.Tag, len(value))
		for i, v := range value {
			out[i] = nbt.Int(v)
		}
		return out, nil
	case nbt.LongArray:
		out := make([]nbt.Tag, len(value))
		for i, v := range value {
			out[i] = nbt.Long(v)
		}
		return out, nil
	}
	return nil, fmt.Errorf("Not a list: %s", nbt.ToString(value))
}

// bookNBTBridges are the book content components' item NBT bridges.
var _ = registerNBTBridges(func() map[int32]nbtBridge {
	return map[int32]nbtBridge{
		ComponentWritableBookContent: wireBridge(
			func(r *ns.PacketBuffer) (nbt.Tag, error) {
				book, err := readWritableBook(r)
				return book.toNBT(), err
			},
			func(w *ns.PacketBuffer, value nbt.Tag) error {
				book, err := writableBookFromNBT(value)
				if err != nil {
					return err
				}
				return book.write(w)
			}),
		ComponentWrittenBookContent: wireBridge(
			func(r *ns.PacketBuffer) (nbt.Tag, error) {
				book, err := readWrittenBook(r)
				return book.toNBT(), err
			},
			func(w *ns.PacketBuffer, value nbt.Tag) error {
				book, err := writtenBookFromNBT(value)
				if err != nil {
					return err
				}
				return book.write(w)
			}),
	}
})

// decodeWritableBookWire re-encodes a network writable_book_content.
func decodeWritableBookWire(buf *ns.PacketBuffer, w *ns.PacketBuffer) error {
	book, err := readWritableBook(buf)
	if err != nil {
		return err
	}
	return book.write(w)
}

// decodeWrittenBookWire re-encodes a network written_book_content, its pages
// through the component codec.
func decodeWrittenBookWire(buf *ns.PacketBuffer, w *ns.PacketBuffer) error {
	book, err := readWrittenBook(buf)
	if err != nil {
		return err
	}
	return book.write(w)
}
