# JavaScript with Vue

- Packages: Vue 3, Vue Router, Pinia, Vite and Axios. For development: Vitest with `@vue/test-utils` and `happy-dom`, ESLint with `eslint-plugin-vue`, and Prettier.
- npm runs everything. `npm run check` runs ESLint, `prettier --check`, the tests and `npm audit`. `npm test` runs the tests alone.
- Adding a package: `npm install name`, with `-D` for a tool. `.npmrc` sets `ignore-scripts=true`. CI and deploys install with `npm ci`.
- ES modules, `const` by default, `===` always. Every promise is awaited, returned or handled, and no `async` callback goes in `forEach`.
- Components use `<script setup>`. Declare every prop with `defineProps`, with its type, and every event with `defineEmits`. Never change a prop.
- `v-for` has a `:key` that is the item's ID, never its index. Never pass user data to `v-html`.
- State shared between views lives in a Pinia store. State one component owns stays in it.
- API calls go through one client module that wraps Axios. Views and stores call it and never call Axios themselves.
- Logic that needs no component goes in modules that don't import Vue, each with a unit test. A component test mounts the component and asserts what the user sees.
- Routes are loaded with `() => import(...)`.
- Hiding a page or button from a user is not access control. The server checks each request.
- Build output is never committed or edited by hand.
- Watch for:
  - Destructuring props, a `reactive` object or a store, which drops reactivity. Use `toRefs` or `storeToRefs`.
  - A `ref` read without `.value` in script.
  - `watch` on a property of a reactive object, which needs a getter: `watch(() => state.id, ...)`.
