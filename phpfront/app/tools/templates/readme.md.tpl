{*noescape*}# {title}

Generated from the module by `atkins docs`. DO NOT EDIT.

{description}

## Pages

{if !$routes}This module draws no page. It owns a data model other modules read: a
schema and the statements over it, and no route.

{else}| Method | Path | Answered by |
|--------|------|-------------|
{foreach $routes as $route}| `{route.method}` | `{route.path}` | [`{route.file}`]({route.file}) |{nl}{/foreach}
{/if}## Operations

{foreach $classes as $class}### `{class.name}`

{class.doc}

| Method | What it does |
|--------|--------------|
{foreach $class.methods as $method}| `{method.signature}` | {method.doc} |{nl}{/foreach}
{/foreach}{if !$classes}This module owns no classes of its own. It reads the instance's tables
through `code/Task`.

{/if}---

The operations are the classes of `storage/` and `code/`, which hold every
statement and every rule this module runs.
