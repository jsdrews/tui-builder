# tuilib: `pkg/form`

What tui-builder needs from tuilib's form, found by running generated
configs against a mock API. **Proposed, for tuilib:** filed as
[tuilib issue](https://github.com/jsdrews/tuilib/issues/137). Written against v0.44.0.

tui-builder opens forms in two places: as a modal over a screen (action
inputs, and the values a screen needs when it opens), and as a whole
program before the first screen (`app.prompts`).

## 1. A form that stands on its own

`app.prompts` runs a `form.Model` by itself. It fills the terminal: fields
stretch the full width from the top-left, with empty space below, and
nothing says which keys work.

**Wanted:**

- A way to centre a form at a sensible width (about 60 columns, like the
  modal) when it has the whole screen, so each caller doesn't lay it out.
- A help line: `tab` next, `shift+tab` back, `enter` submit, `esc` cancel.
  The fields' `Help()` is there, but nothing draws it. A modal needs this
  as much as a full screen does.
- Field spacing that reads well by default. `FieldSpacing` defaults to 0,
  so on a line-border surface the fields touch.

## 2. A note on a field

Nothing in `TextOptions`, `SelectOptions` or `ConfirmOptions` can say what
a field is for, so a label like "Part" is all a user gets.

**Wanted:** `Note string` on each options struct, drawn under the field in
a muted style and wrapped to its width.

**Today:** `guidedField` in `internal/build/fields.go` wraps `form.Field`,
appends the note in `View`, and borrows `Styles.Placeholder` for its
colour. It can go once this lands.

## 3. A required select that highlights when it's reached

`RequirePick` starts with nothing highlighted, which is right, but it stays
that way when the field gets focus. Tabbing to it shows no cursor at all
until the first arrow key, so it looks broken.

**Wanted:** on `Focus()`, a `RequirePick` select with nothing chosen
highlights its first option. Tabbing past it counts as picking that
option; a form submitted without reaching the field still fails. That
keeps the point of `RequirePick`: an answer is never submitted unseen.

**Today:** `guidedField.Focus` sends the select a down key. It can go once
this lands.

## 4. Knowing how tall a form is

A form can't say how many rows it needs. tui-builder estimates it with
`build.FieldRows`, plus 5 for the frame, its padding and the submit button,
to size the modal. An estimate that's short clips the form: it scrolls,
and the submit button sits below the fold.

**Wanted:** `Model.Height(width int) int`, the rows the form needs at that
width, frame and notes included. `FieldRows` can go once this lands.

## 5. Long titles

A title wider than the frame is cut off with no ellipsis. A form title can
be an API's operation summary, so this is easy to hit.

**Wanted:** truncate with `…`, or wrap.

## Order

3 is the smallest and removes a visible bug. 2 and 4 remove the rest of
the workaround. 1 is the biggest improvement to how forms look.
