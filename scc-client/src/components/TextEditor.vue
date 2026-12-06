<script setup lang="ts">
// A plain-text editor that shows what is invisible, like a word processor: spaces as ·, line ends
// as ¶, and {{first_name}} as a chip. CodeMirror 6 does the editing; this only configures it.
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Compartment, EditorState } from '@codemirror/state'
import { defaultKeymap, history, historyKeymap } from '@codemirror/commands'
import {
  Decoration, EditorView, MatchDecorator, ViewPlugin, WidgetType, highlightWhitespace, keymap,
  type DecorationSet, type ViewUpdate,
} from '@codemirror/view'

// marks: show spaces (·) and line ends (¶); on unless turned off.
// bare: no frame of its own (it sits inside a preview: edit in place); autofocus: focus when it opens.
const props = withDefaults(defineProps<{ singleLine?: boolean; disabled?: boolean; marks?: boolean; bare?: boolean; autofocus?: boolean }>(), { marks: true })
const model = defineModel<string>({ required: true })
// chip: a click on a {{variable}} in the text, with where it is, so the parent can offer to change
// or remove it (the click opens the same menu a right-click does).
// done: Escape ends the editing (clicking elsewhere does not: the cursor stays where it was, so a
// variable inserted from a menu goes there).
const emit = defineEmits<{ chip: [range: { from: number; to: number } | undefined]; done: [] }>()
const host = ref<HTMLElement>()
let view: EditorView | undefined

class Pilcrow extends WidgetType {
  toDOM(): HTMLElement {
    const s = document.createElement('span')
    s.className = 'cm-pilcrow'
    s.textContent = '¶'
    return s
  }
}

// ¶ at the end of every line but the last: where a new line starts.
const lineEnds = ViewPlugin.fromClass(class {
  decorations: DecorationSet
  constructor(v: EditorView) { this.decorations = this.build(v) }
  update(u: ViewUpdate) { if (u.docChanged || u.viewportChanged) this.decorations = this.build(u.view) }
  build(v: EditorView): DecorationSet {
    const marks = []
    for (let n = 1; n < v.state.doc.lines; n++) {
      marks.push(Decoration.widget({ widget: new Pilcrow(), side: 1 }).range(v.state.doc.line(n).to))
    }
    return Decoration.set(marks)
  }
}, { decorations: (p) => p.decorations })

const placeholders = new MatchDecorator({ regexp: /\{\{\s*[^{}]*?\s*\}\}/g, decoration: Decoration.mark({ class: 'cm-placeholder' }) })
const chips = ViewPlugin.fromClass(class {
  decorations: DecorationSet
  constructor(v: EditorView) { this.decorations = placeholders.createDeco(v) }
  update(u: ViewUpdate) { this.decorations = placeholders.updateDeco(u, this.decorations) }
}, { decorations: (p) => p.decorations })

// The marks live in a compartment, so the switch turns them on and off without rebuilding the editor.
const markers = new Compartment()
const markExtensions = () => (props.marks ? [highlightWhitespace(), lineEnds] : [])
watch(() => props.marks, () => view?.dispatch({ effects: markers.reconfigure(markExtensions()) }))

onMounted(() => {
  view = new EditorView({
    parent: host.value,
    state: EditorState.create({
      doc: model.value,
      extensions: [
        markers.of(markExtensions()),
        chips,
        // CodeMirror's own keys (arrows, Backspace, Delete…) so they respect the pieces below, and undo (Cmd/Ctrl+Z)
        history(),
        keymap.of([...defaultKeymap, ...historyKeymap]),
        // a {{variable}} is one piece: the cursor jumps over it and Backspace or Delete removes it whole
        EditorView.atomicRanges.of((v) => v.plugin(chips)?.decorations ?? Decoration.none),
        EditorView.lineWrapping,
        EditorView.editable.of(!props.disabled),
        props.singleLine ? EditorState.transactionFilter.of((tr) => (tr.newDoc.lines > 1 ? [] : tr)) : [],
        EditorView.updateListener.of((u) => { if (u.docChanged) model.value = u.state.doc.toString() }),
        EditorView.domEventHandlers({
          mousedown(e, v) {
            const hit = chipUnder(e, v)
            emit('chip', hit)
            if (hit && e.button === 0) {
              e.preventDefault()
              e.target?.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, clientX: e.clientX, clientY: e.clientY }))
            }
            return false
          },
          keydown(e) {
            if (e.key === 'Escape') { emit('done'); return true }
            return false
          },
          contextmenu(e, v) {
            emit('chip', chipUnder(e, v))
            return false
          },
        }),
      ],
    }),
  })
  if (props.autofocus) { view.focus(); view.dispatch({ selection: { anchor: view.state.doc.length } }) }
})

// A new value from outside (the AI's draft, a reload) replaces the text.
watch(model, (v) => {
  if (view && v !== view.state.doc.toString()) view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: v } })
})
onBeforeUnmount(() => view?.destroy())

// The {{variable}} the pointer is really on: the event's target must be a chip (a click in the empty
// space after one, at the end of a line, maps to the chip's end position but is not on it).
function chipUnder(e: MouseEvent, v: EditorView): { from: number; to: number } | undefined {
  if (!(e.target instanceof Element) || !e.target.closest('.cm-placeholder')) return undefined
  const pos = v.posAtCoords({ x: e.clientX, y: e.clientY })
  return pos === null ? undefined : chipAt(v.state.doc.toString(), pos)
}

// The {{variable}} that covers position pos, if any.
function chipAt(text: string, pos: number): { from: number; to: number } | undefined {
  for (const m of text.matchAll(/\{\{\s*[^{}]*?\s*\}\}/g)) {
    if (m.index! <= pos && pos <= m.index! + m[0].length) return { from: m.index!, to: m.index! + m[0].length }
  }
  return undefined
}

// insert puts text where the cursor is (or at the end) and keeps the focus in the editor.
defineExpose({
  // replace puts text in place of the range (changing one variable for another).
  replace(range: { from: number; to: number }, text: string): void {
    view?.dispatch({ changes: { from: range.from, to: range.to, insert: text }, selection: { anchor: range.from + text.length } })
    view?.focus()
  },
  insert(text: string): void {
    if (!view) return
    const at = view.state.selection.main
    view.dispatch({ changes: { from: at.from, to: at.to, insert: text }, selection: { anchor: at.from + text.length } })
    view.focus()
  },
})
</script>

<template>
  <div ref="host" class="scc-editor text-sm" :class="[bare ? 'scc-bare' : 'rounded-md ring ring-default bg-default', { 'opacity-60': disabled }]" />
</template>

<style>
.scc-editor .cm-editor { padding: 0.5rem 0.75rem; }
.scc-bare .cm-editor { padding: 0; background: transparent; }
.scc-bare .cm-editor.cm-focused { outline: none; }
.scc-bare .cm-content { padding: 0; font: inherit; user-select: text; -webkit-user-select: text; } /* the preview around it is not selectable */
/* The caret in the theme's text color (CodeMirror's default is black: invisible on dark). */
.scc-editor .cm-content { caret-color: var(--ui-text-highlighted); }
.scc-editor .cm-cursor, .scc-editor .cm-dropCursor { border-left: 2px solid var(--ui-primary); }
.scc-editor .cm-editor.cm-focused { outline: 2px solid var(--ui-primary); border-radius: 0.375rem; }
.scc-editor .cm-highlightSpace { background-image: radial-gradient(circle at 50% 55%, var(--ui-text-dimmed) 15%, transparent 20%); }
.scc-editor .cm-pilcrow { color: var(--ui-text-dimmed); padding-left: 1px; }
.scc-editor .cm-placeholder { background: color-mix(in oklab, var(--ui-primary) 20%, transparent); border-radius: 4px; padding: 0 2px; }
</style>
