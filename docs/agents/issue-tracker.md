# Issue tracker

Use the Jira story key to connect the source story, the spec, and its implementation tasks.

| Artifact | Location | Use |
| --- | --- | --- |
| Source story | `docs/jira/<STORY-KEY>-<slug>.md` | Read for the original requirement and acceptance criteria. |
| Spec | `docs/specs/<STORY-KEY>-<slug>.md` | Write the agreed behavior and testing decisions here with a link to the source story. |
| Implementation task | `docs/tickets/<STORY-KEY>/<NN>-<slug>.md` | Write one file per approved task, numbered in dependency order from `01`. |

## Publishing rules

- Treat the source story as read-only during `/to-spec` and `/to-tickets`.
- For `/to-tickets`, resolve a story key or story path to its linked spec in `docs/specs/`. If there is no matching spec, ask which plan to use.
- Present independently verifiable slices and their blockers for approval before writing any task files.
- Give each task an identity such as `PORTAL-101/01`. Use the Jira story key as the parent reference.
- Write each task using the template below. Link `Parent` to the source story and `Spec` to the agreed spec. Use relative links for blocking tasks.
- Apply the configured ready-for-agent label to approved tasks.

## Implementation task template

```md
# <STORY-KEY>/<NN> · <Task title>

- **Issue type:** Task
- **Parent:** <source story link>
- **Spec:** <spec link>
- **Status:** To Do
- **Labels:** <configured readiness label>

## What to build

<Independently verifiable outcome>

## Acceptance criteria

- [ ] <Observable requirement>

## Blocked by

- <Task link, or None>
```
