# Design system

How the app looks and why. The tokens live in `fe/src/styles/variables.css`; this file records the decisions behind them and when to use each part.

Every component and role here says what it's for and what it's **not** for. When adding a component, add both. Usage notes are text only: they live in this file, where people and agents read them, not in screenshots that go out of date.

## Principles

1. **Usable first.** Clarity and ease of use always win over looking distinctive. If a design choice makes the app harder to understand or use, drop the choice.
2. **Calm utility for doing, guidebook for reading.** Screens where the Traveler acts (camera, buttons, forms, navigation) follow familiar platform conventions. Screens where the Traveler reads (a Sight's name, its Insight) get the character of a good printed guidebook.
3. **Check every choice against four words: calm, knowledgeable, warm, unhurried.**

## Type

### Fonts

- **Interface font: the system font** (`system-ui`: San Francisco on iOS, Roboto on Android). Use it for buttons, labels, forms, navigation and metadata. It is legible at small sizes and feels native on each platform.
- **Reading font: Literata**, bundled with the app as variable font files (upright and italic, each split into Latin and Latin Extended, about 190 KB in all). Use it for a Sight's name and its Insight (`.reading-title`, `.reading`). It was designed for long reading on screens and gives the warm, guidebook character.

Never set buttons, inputs or navigation in Literata. Body text in the reading font belongs to reading screens only.

### Type scale

The text sizes come from a 16px base and a ratio of **1.2** (a minor third). Each step is the one below multiplied by 1.2, rounded to whole pixels:

| Step | Size |
|---|---|
| -2 | 12px (the minimum: 11px is too small to read comfortably on a phone) |
| -1 | 13px |
| 0 | **16px** (base) |
| 1 | 19px |
| 2 | 23px |
| 3 | 28px |

Use only these sizes. Write them in `rem` so they all grow together when the Traveler makes text bigger.

The text grows with the phone's own text-size setting (Dynamic Type on iOS, Font size on Android). The layout has to stay usable at 200%.

### Line height and reading text

- Interface text: base size (16px), line height 1.5.
- Insight text: step 1 (19px), line height 1.6, in Literata. That's about 40 characters per line on a typical phone, slightly under the usual 45–75. A bigger size is worth it because Travelers read outdoors, in glare and at arm's length.

## Colour

### Light only, for now

The app has a light theme only. Dark mode is planned, so components use only the colour roles, never a raw colour value. Adding dark mode later then means adding a dark value for each role, with no changes to the components.

### Colour roles

Components use only these roles, never a raw colour. A role names what a colour is *for*, and each role has one meaning.

| Group | Role | Use for | Never use for |
|---|---|---|---|
| Base | `background` | The screen behind everything | |
| | `surface` | Things on top of the background: cards, inputs, sheets | |
| | `text` | Main text | |
| | `text-muted` | Secondary text: dates, hints, metadata | Anything the Traveler must read to continue |
| | `border` | Decorative lines: dividers, card edges | Edges of anything interactive |
| | `border-strong` | Edges you need to see to use something: inputs, secondary buttons (at least 3:1 contrast with its background) | |
| Brand | `primary` | The main action, links, selected items | Status messages |
| | `on-primary` | Text and icons on `primary` | |
| | `primary-soft` | Selected state, light highlight | |
| | `focus` | The focus ring around the active element | Anything decorative |
| Status | `danger`, `danger-soft` | Errors, destructive actions | Emphasis or decoration |
| | `on-danger` | Text on a filled `danger` button | |
| | `warning`, `warning-soft` | Caution | Emphasis or decoration |
| | `success`, `success-soft` | Confirming that something worked | Emphasis or decoration |

`*-soft` is a tinted background. The text on it uses the matching strong colour. All text has at least 4.5:1 contrast with its background.

### Primary colour

`primary` is **deep teal, `#0f766e`**. White text on it has 5.5:1 contrast. It can't be confused with `danger` (red) or `success` (green), so the main action never looks like a status. Blue was rejected as too generic, terracotta as too close to `danger`, and green as too close to `success`.

### Values

Neutrals are **warm greys on an off-white background**, with white surfaces. White cards stand out from the background without shadows, which gives a hint of printed paper.

| Role | Value | Contrast |
|---|---|---|
| `background` | `#faf8f4` | |
| `surface` | `#ffffff` | |
| `text` | `#1f1b16` | 16:1 on background |
| `text-muted` | `#5c564e` | 6.8:1 on background |
| `border` | `#e7e3dc` | decorative only |
| `border-strong` | `#8a8379` | 3.5:1 on background, 3.8:1 on surface |
| `primary` | `#0f766e` | 5.5:1 with `on-primary` |
| `on-primary` | `#ffffff` | |
| `primary-soft` | `#e3f1ef` | `primary` text on it: 4.7:1 |
| `focus` | same as `primary` | 5.2:1 on background |
| `danger` / `danger-soft` | `#b91c1c` / `#fbeaea` | 5.6:1 |
| `on-danger` | `#ffffff` | 6.5:1 on `danger` |
| `warning` / `warning-soft` | `#a35a00` / `#fdf1dc` | 4.7:1 |
| `success` / `success-soft` | `#166534` / `#e6f4ea` | 6.3:1 |

The focus ring uses `primary` rather than a separate blue, so the app has only one brand colour.

## Spacing

### Scale

Use only these gaps: **4 · 8 · 12 · 16 · 20 · 24 · 32 · 48 · 64 px**. The scale is the usual 8px grid with 4px half-steps. 20px is an added step, used for screen edges.

### Density: comfortable

| Gap | Size |
|---|---|
| Screen edges (left and right) | 20px |
| Between items in a list | 12px |
| Inside a card or list item | 16px |
| Between closely related things (a label and its value, a Sight Kind and the Sight's name) | 4–8px |
| Between sections | 32px |

Spacing shows what belongs together: related things sit close, and separate groups get more space between them. Use space before adding a line or a box.

### Touch targets

Anything tappable is at least 44×44px, whatever the density. If something looks smaller, its tappable area still extends to 44px.

## Shape

| Element | Radius |
|---|---|
| Controls: buttons, inputs | 8px |
| Cards, sheets, grouped lists | 12px |
| Small elements: tags, chips, small toggles | fully round (pill) |

Larger things get a larger radius than the things inside them. Pill shapes mark small elements, so a full-size button or an input is never a pill.

## Buttons and small elements

Loudness shows what matters. If everything is loud, nothing stands out.

| Kind | Looks like | Use for | Don't use for |
|---|---|---|---|
| **Primary** | Filled `primary`, `on-primary` text | The one most important action on the screen | More than one per screen. Use secondary for the others. |
| **Secondary** | `surface`, `border-strong` edge | Other real actions | The main path when one action is clearly the main one |
| **Text** | `primary` text, no border | Minor actions: "Forgot password?" | The main path. Destructive actions. |
| **Danger** | `danger` outline. Filled `danger` only in the confirmation step | Destructive or hard-to-undo actions: Sign Out, deleting a Capture | Emphasis. A filled red button outside a confirmation. |
| **Chip** | Small pill, `border-strong` edge, 32px tall (44px tap area) | A small action that belongs to a piece of content: Read Aloud on an Insight | Screen-level actions. Use a button. |
| **Pill toggle** | Pill track; the selected option is raised on `surface` | Switching between 2–3 views of the same content: Summary / Detailed | Actions, or more than 3 options |
| **Switch** | On/off track at the right end of a settings row, with a label and one line of `text-muted` explaining it | Settings that stay on until changed: Auto Read | Actions that happen once. Use a button or chip. |
| **Tag** | Tinted pill, no border, uppercase | Labels: a Sight Kind, "Guess" | Anything tappable. A tag must never look tappable. |

All buttons are at least 44px tall and use the interface font, never Literata.

In code: `.button` (secondary), `.button-primary`, `.button-text`, `.button-danger`, `.button-danger-confirm`, `.chip` (with `aria-pressed` while active), `.switch` on a checkbox, `.pill-toggle` around radio buttons, `.tag` and `.tag-guess`.

## Inputs

- **The label sits above the field** (13px, semibold) and is always visible. Never use placeholder text as the label: it disappears as soon as the Traveler types.
- **The field** has a `surface` fill, a `border-strong` edge, 8px corners and is at least 44px tall.
- **Input text is at least 16px.** iOS zooms the whole screen in when a field with smaller text is focused.
- **Focus:** the border turns `primary`, with a soft ring around the field.
- **Help text** sits below the field in `text-muted`.
- In code: `.field`, `.field-label`, `.field-help`, `.field-error`, and `aria-invalid="true"` on the input.
- **Errors** sit below the field they belong to, in `danger`, with an icon and a sentence that says what's wrong. The border turns `danger` too. Never show an error by colour alone.

## Navigation

The app has three main places, shown in a **bottom tab bar**: **Captures** (the Traveler's history), **Camera** and **Settings** (AI Connection, Guide Language, Sign Out).

- Camera is the middle tab, raised as a teal circle, because taking a Capture is the main action and should be one tap away from anywhere.
- The selected tab uses `primary`. The others use `text-muted`. Each tab has an icon and a label: icons alone are ambiguous.
- A single Capture opens on top of the place it was opened from, with a back button at the top left.
- The tab bar is hidden on the Camera screen and on a single Capture's screen, so photos and reading get the full screen.
- Don't use a hamburger menu or hide a main place behind a menu: what people can't see, they don't use.

## Layout patterns

These six screen skeletons show the vision. They are a rough guide, not a spec: the details of each screen get decided when its feature is built, and the patterns here get updated to match.

1. **List:** a big title and grouped rows in white cards. For Captures. The tab bar is visible.
2. **Reading:** the photo at the top, with the text on a panel that slightly overlaps it. For a Capture and its Insight. No tab bar. This is where the guidebook character lives: Literata, 19px Insight text, plenty of space.
3. **Grouped settings:** sections of rows in white cards, like the phone's own Settings app.
4. **Form:** a title and fields at the top, the primary button at the bottom within thumb reach. For Sign In, Sign Up and AI Connection.
5. **Full-screen camera:** edge to edge, controls float on top, at most one line of hint text.
6. **Empty state:** what a list shows before it has any items: what this place is for, and one primary button to start.

## Unidentified Insights

An **Unidentified** Capture's Insight is a guess, and the Traveler has to know it:

- **On screen:** a `Guess` tag (in the `warning` colours) next to the Sight Kind tag. Nothing else: no notice box, no special title.
- **In the text itself:** the Insight opens with a hedge such as "Not sure exactly what this is, but it looks like…", so the uncertainty is part of what the Traveler reads, and of what they hear with Read Aloud or Auto Read, when they may not be looking at the screen.
- Don't use a separate warning notice for this. The hedge in the text does that job.

## Wording

Text on screen uses plain, everyday words, even where the glossary uses a domain term. Glossary terms are for code, docs and i18n keys. The i18n values are what Travelers read.

| Glossary term (code) | On screen | Notes |
|---|---|---|
| Capture | photo | The Captures tab is labeled **History** |
| Camera tab, shutter | no text: the round button only | Accessible label "Take photo" |
| Insight | usually no label: the text speaks for itself | Where a word is needed (errors, settings): "info", e.g. "Couldn't load the info" |
| Sight | its name, or "what you photographed" | Rarely needs a noun |
| Landmark, Natural Site, Artwork | Landmark, Nature, Art | Tag labels |
| Summary, Detailed | Short, Detailed | |
| Read Aloud | Read aloud | |
| Auto Read | Read aloud automatically | Help text: "Start reading as soon as the info appears." |
| Guess | Guess | Tag on an Unidentified Insight |
| AI Connection | AI account | |
| Guide Language | Language | |
| Sign In, Sign Up, Sign Out | Sign In, Sign Up, Sign Out | |
| Verify Email, Verified | verify your email | The screen that waits for it is "Check your email" |
| Verification Link | link | |

When a new term gets a glossary entry, its screen word gets a row here.

## Containers and notices

| Kind | In code | Use for | Don't use for |
|---|---|---|---|
| **Page** | `.page` | The content of a screen, with the 20px screen edges | Nesting inside another page |
| **Stack** | `.stack` | Spacing a column of items 16px apart | Spacing between sections. Use `.section`. |
| **Section** | `.section` | Groups on a screen, 32px apart | Items within one group |
| **Card** | `.card` | A white surface that groups related content on the background | Wrapping a single element, or nesting cards in cards |
| **Alert** | `.alert` `.alert-danger` | A message about the whole form or screen, such as "The email or password is wrong" | An error that belongs to one field. Use `.field-error`. Labeling an Unidentified Insight. Use the `Guess` tag. |
| **Success alert** | `.alert` `.alert-success`, with `role="status"` | Confirming an action that leaves the screen as it was, such as "Sent. Check your email." | Confirming an action whose result the screen already shows. |
