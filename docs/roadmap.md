# Roadmap

- **Other objects:** comparisons for operations, paths and the rest, each
  kind in a package of its own, added as they are actually needed.
- **The same schema written differently** counts as different:
  - `required` or `enum` with the same values in another order. For
    `SameShape` the order means nothing, but a generator may name or list
    values in it.
  - a `default`, `enum`, `const` or extension that holds an object or list
    with other spaces or line breaks, such as one indented deeper.
