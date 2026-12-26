# plugin-cpu

The capability type `cpu`: processor cores that a node is given.

## What it provides

- `type:cpu` — an entry of `need:` or `use:` that names how many processor cores a deployment gets.

## Use it

A repository that names the type declares this plugin in its `charly.yml`, unless its charly has the type built in:

```yaml
plugin:
  cpu: '@github.com/opencharly/plugin-cpu:<release>'
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-cpu/tags). Without the
declaration, `charly box validate` answers that no plugin serves the type.

A node then names it:

```yaml
compiler:
  description: Compiles large programs.
  need:
    cpu:
      core: {count: 4}
```

- `core` is the only word, and `count` is how many cores the deployment gets at most.
- Under `need:`, the deployment does not start on a host that cannot give them. Under `use:`, it then starts without the limit.
- Deployments share the cores of the host. With `core: {count: 4, exclusive: true}`, one deployment has them alone while it runs.

`charly box validate`, run in the repository's root, checks how the entries are written.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-cpu/plugin-cpu/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
