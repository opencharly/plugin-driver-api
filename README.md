# plugin-driver-api

The capability type `driver_api`: the programming interface of a driver, such as `podman`.

## What it provides

- `type:driver_api` — an entry of `need:` or `use:` that names the programming interface of a container engine or a hypervisor.

## Use it

A repository that names the type declares this plugin in its `charly.yml`, unless its charly has the type built in:

```yaml
plugin:
  driver-api: '@github.com/opencharly/plugin-driver-api:<release>'
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-driver-api/tags). Without the
declaration, `charly box validate` answers that no plugin serves the type.

A node then names it:

```yaml
dashboard:
  description: Shows the containers of the host.
  need:
    driver_api:
      podman: {}
```

- The type is written `driver_api`. Under `plugin:` it is declared as `driver-api`.
- The key is the word of the driver whose interface the software in the node speaks to. The deployment gets its socket.
- It says nothing about the driver that runs the deployment. The settings of charly on the host choose that one.
- Under `need:`, the deployment does not start on a host where that driver cannot be reached. Under `use:`, it then starts without it.
- Software that speaks to the engine can do everything the engine can do. A pod that only runs containers of its own needs the type `isolation` with `userns: {}` and the type `device` with `fuse: {}` and `tun: {}` instead.

`charly box validate`, run in the repository's root, checks how the entries are written.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-driver-api/plugin-driver-api/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
