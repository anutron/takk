## Context

`Service.Bootstrap` writes `HumanName` to the human principal's `display_name` on every call. Argus calls it on every daemon start. The embedded Settings page from v0.8.0 stores board settings in `<DataDir>/config.toml`.

## Decisions

### Store the saved name in config.toml

The page saves the name under the top-level `display_name` key in the board's `config.toml`, next to the other embedded settings. A schema migration is not needed, and the name follows the rule that the board stores its settings in its data directory. The key is not part of the standalone registry, so standalone Settings does not show it.

### Bootstrap uses the saved name

`Server.Bootstrap` replaces `HumanName` with the saved name when the Settings page is enabled and a non-blank name is saved. With no saved name, the host's name still applies, so a host can keep setting a default until the owner chooses a name. When the page is disabled, the saved value is ignored, as with the other embedded settings.

### Apply live

Saving the name also updates the owner principal's `display_name` through a new `Service.SetDisplayName`, so attribution changes without a restart. The page reads the saved name, or the principal's current name when none is saved.

## Risks and trade-offs

- If the owner has not been bootstrapped yet, the live update changes no row. The saved value applies at the next bootstrap.
