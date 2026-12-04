## MODIFIED Requirements

### Requirement: Declarative, versioned kinds

The service SHALL ship decision, FYI, action and todo definitions and allow authorized API callers to publish arbitrary namespaced kinds within configured resource limits. Each immutable version SHALL define usage guidance, fields, states, transitions, presentation and delivery. Existing items SHALL retain their stored version until an explicit validated migration or a validated integration re-kind. Kind definitions SHALL use supported declarative primitives and MUST NOT execute code or grant access. Enabling a published kind on one board SHALL leave the enabled kinds on other boards intact.

#### Scenario: An installation enables seven kinds

- **WHEN** An authorized caller publishes three custom kinds and enables them alongside the four presets
- **THEN** Agents can discover all seven with their purposes and post items that validate against the selected definitions

#### Scenario: A kind definition changes

- **WHEN** An item pinned to version one is read after version two is published
- **THEN** Its validation, history and controls still use version one

### Requirement: Preset transitions

Decision SHALL support free-text or structured answers, including a required note for an alternate choice when configured, non-resolving comments and dismissal. FYI SHALL support read, comment and silent dismiss. Action SHALL support defer and done. Todo SHALL support readiness or trigger metadata, human start and done or dropped. Started todos SHALL remain open for an authorized agent, integration or administrator to resolve. Human decision dismissals SHALL create a notice. Other decision dismissals SHALL be silent. Command and trigger fields SHALL be descriptive.

#### Scenario: Starting a todo preserves its work

- **WHEN** A human starts a current, open todo with trigger metadata
- **THEN** It stays open with a start timestamp and the original trigger
- **AND** An authorized non-human can resolve it while a human cannot mark it done or dropped

#### Scenario: Invalid action outcome

- **WHEN** A human attempts to drop an action item
- **THEN** The transition is rejected and creates no completion notice
