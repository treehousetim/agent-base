# Agent instructions (user interfaces)

Instructions for any coding agent building or changing a user interface in this repository: screens, components, layout, styling, and the words on them.

Every visual choice should communicate state, hierarchy, or meaning. If it doesn't, leave it out.

## Things to avoid

### Layout and color

- Monospace uppercase eyebrows or numbered tactical labels above headers or cards.
- Generic indigo, violet, or purple primary colors, 135° gradients, and aurora or blob backgrounds.
- Nested cards, fingernail or notch cards, or rigid grids of identical bordered cards.
- Over-corrected "tasteful" AI aesthetics: oatmeal or cream backgrounds, high-contrast serif + mono pairings, terracotta or sage accents, decorative `//` marks.

### Status and decoration

- Pulsing badges, radar dots, or status pills on normal or static states (ACTIVE, VERIFIED, LIVE, SYNCED, SYSTEM READY). Show status when it changes or needs attention, not to prove the screen is alive.
- Unmotivated animations, gradients, borders, blurs, or flourishes that don't communicate state or hierarchy.
- Decorative icons that add color but no meaning.
- Emoji prefixes on headers, navigation, buttons, or bullets.

### Copy

- Context leakage: UI copy that mentions the backend, architecture, build tools, client-side processing, prompts, or internal state. Write about what the user is doing, not how the app does it.
- Performative marketing copy: Elevate, Supercharge, Unleash, Streamline, Empower, Unlock, Transform, "command center", "cutting-edge", and the like. Say plainly what the thing does.
- Empty taglines, button labels repeated by an explanation next to them, or instructional labels on disabled buttons.

## Before calling UI work done

- Read every string on the screen as a human user would. Remove any that says nothing they need.
- For each color, border, icon, and animation, name the state or hierarchy it communicates. Remove the ones you can't.
- Check that status indicators appear only for states that change or need action.
