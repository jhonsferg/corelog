# CoreLog user guide

This guide describes how to use CoreLog according to what you can do in each project. The permission rules are the ones the server enforces; the interface hides or disables what you cannot do, but the API always makes the final decision.

The CoreLog interface is in Spanish, so this guide quotes screen, menu and button names as they appear in the application.

## Signing in and creating an account

Sign in with your email and password. If your account has two-step verification, CoreLog also asks for the code from your authenticator application.

![Sign-in screen](assets/guia/inicio-de-sesion.webp)

*Signing in.*

To create an account, registration has three steps: your details (first names, last names and phone with country code), your account (email and password) and privacy, where you read and accept the mandatory legal documents. Consent to receive product news is optional.

![Registration, step 1: your details](assets/guia/registro-datos.webp)

*Registration, step 1: personal details.*

![Registration, step 3: consents](assets/guia/registro-consentimientos.webp)

*Registration, step 3: reading and accepting the legal documents.*

## The active organization

The organization chosen in the selector is your workspace: projects, boards, issues, search, favorites, recent items, the home summary, the calendar and the timesheet show only its data. Switch organization to see the others. Notes and notifications are personal and follow you across organizations.

## Roles

There is one global role and three project roles.

- **Global administrator:** can do everything in every project.
- **Project lead:** manages the project, its members, the board, the status workflow and the sprints.
- **Contributor:** works on the project's issues: creates them, edits them, moves them on the board and comments.
- **Viewer:** sees the project and its issues, and can watch issues. Cannot change anything.

Anyone who is not a member of a project does not see it: not in the list, not in search, not in the calendar.

## Permission matrix

| Action | Admin | Lead | Contributor | Viewer | No access |
|---|:-:|:-:|:-:|:-:|:-:|
| View project and issues | Yes | Yes | Yes | Yes | No |
| Edit project details | Yes | Yes | No | No | No |
| Delete project | Yes | Yes | No | No | No |
| Manage members and roles | Yes | Yes | No | No | No |
| Create and edit issues | Yes | Yes | Yes | No | No |
| Comment and attach | Yes | Yes | Yes | No | No |
| Watch an issue | Yes | Yes | Yes | Yes | No |
| Move cards and order the backlog | Yes | Yes | Yes | No | No |
| Manage board and WIP limits | Yes | Yes | No | No | No |
| Manage status workflow | Yes | Yes | No | No | No |
| Plan, start and close sprints | Yes | Yes | No | No | No |

Organization owners and administrators act as lead in all its projects, including private ones. The matrix describes the default permission scheme; each project can have its own scheme (see "Projects").

## Navigation

- **Issues:** list with filters and saved search, and the detail of each issue with comments, attachments, links, labels, history and watching.
- **Projects:** list of your projects. From each project you reach its board, backlog, sprints and calendar.
- **Board:** columns by status. Drag a card to another column to change the issue's status. A column whose WIP limit is full accepts no more cards. If you are lead, you can set each column's limit in its header.
- **Backlog:** every issue of the project in priority order. Use the arrows to move an issue up or down.
- **Sprints:** plan a sprint with name, goal and dates. There can only be one active sprint per project. When a sprint is closed, unfinished issues move to the backlog or to another planned sprint. The burndown chart shows the remaining work against the ideal line, and needs start and end dates.
- **Calendar:** sprint starts and ends, issue due dates and your own events of the month. You can view it as a grid or a list (on mobile the day is shown).
- **Roadmap, reports and dashboards:** each project has its roadmap (`Projects > project > Roadmap`) and reports; in **Paneles** you build your own gadget boards. See the corresponding sections below.
- **Administration:** the administration application (`/admin`) gathers the organization (summary, members, catalogues, fields, statuses, invitations, legal documents), the organization's notifications, webhooks and the audit. For the platform it adds the mail queue, scheduled jobs and the global audit.
- **My summary:** your open issues, the overdue ones, your projects, the active sprints of those projects and the most urgent issues.
- **Search:** in the header, searches projects (by name or key) and issues (by title or description). Only what you can see appears. Type at least two characters.
- **Notifications:** the header bell shows how many unread notices you have and updates in real time. See "Notificaciones".

## Projects

![Project list](assets/guia/proyectos-lista.webp)

*Project list with search, filters and sorting.*

### Creating a project

Whoever creates a project becomes its lead. Organization owners and administrators can create projects, as can members when the organization's policy allows it. Guests cannot create projects.

When creating the project you provide:

- **Name** (up to 120 characters) and optional **description**.
- **Key**: 2 to 10 characters, starting with a letter and using only letters and numbers. It is stored in uppercase (for example `CORE`). You can use the key instead of the identifier in API addresses.
- **Template** (see the next table).
- **Visibility**: open or private.
- **Color** and **icon** to recognize the project in the interface.

The key must be unique within the organization among projects that are not deleted. If it is taken, the form says so before creating. Deleting a project frees its key.

### Templates

| Template | Type | Sprints | Board columns | Issue types |
|---|---|:-:|---|---|
| Scrum | Scrum | Yes | To Do, In Progress, In Review, Done | Epic, Story, Task, Bug, Subtask |
| Kanban | Kanban | No | To Do, In Progress, In Review, Done | Epic, Story, Task, Bug, Subtask |
| Task tracking | Kanban | No | To Do, In Progress, Done | Task, Subtask |
| Bug tracking | Kanban | No | New, Confirmed, In Progress, Resolved, Closed | Bug, Regression, Incident, Improvement |

The template defines the default board, the workflow statuses and the issue types. Only Scrum has a sprint backlog. You can change a Scrum project to Kanban and vice versa. A task tracking or bug tracking project cannot become Scrum.

### Visibility

- **Open:** every member of the organization sees the project and its issues. Guests only see it if they have explicit access (member of the project or of a team with access).
- **Private:** seen by the organization's owners and administrators, project members and members of teams with access. For anyone else the project does not exist: the API answers 404 and it does not appear in lists, searches or favorites.

The default visibility of new projects is defined by the organization.

### Project roles

Each person with access has a role in the project: **lead**, **contributor** or **viewer**.

- **Lead:** manages the project: details, members and roles, board, status workflow, sprints, components, issue deletion, archiving and deletion. A project always keeps at least one lead.
- **Contributor:** creates, edits and assigns issues, moves them on the board, comments, attaches files, links issues, logs time and uses bulk changes. Does not manage the board, sprints, components or members.
- **Viewer:** sees the project, watches and votes for issues, consults reports and exports. Changes nothing. Can only change the status of an issue they are assigned to.

A user can have a direct role and also inherit a team's. The broadest one applies.

Guests of an organization receive no role for belonging to it: they need a direct role or one through a team. An organization member sees open projects as viewer even if not in the project.

### Team access

The lead can give an organization team a role in the project (lead, contributor or viewer). That role applies to every member of the team, including those who join later. Only teams of the same organization can be granted. To remove access, delete the team's grant; members with a direct role keep it.

### Permission scheme

Each project can adjust what each role may do. The default scheme is the matrix above. The lead edits the scheme per permission: chooses which holders have it (lead, contributor, viewer, org_admin, reporter, assignee, watcher). Changes apply from the next request.

Rules the server always checks:

- The lead role must keep `manage_members` and `edit_project`.
- `delete_project` must remain assigned to lead or org_admin.
- `browse_project` must include viewer, contributor or lead, so someone can see the project.

Example: if you grant "create issues" to viewer, a viewer can create issues in that project. If you remove "create issues" from contributor, they can no longer create them, even though they are still a member. To return to the default scheme, use "Reset": all of the project's own rules are removed.

### Favorites and recents

- **Favorites:** star a project to keep it at the top of the projects menu. Only those you can still see appear.
- **Recents:** a project is recorded every time you open it. The menu shows the latest ones.

### Archiving and deleting

- **Archiving** leaves the project read-only: you cannot change its name, configuration, visibility or template, and the API answers 409 (`project.archived`). The project disappears from the normal list and can be seen with the archived filter. **Restaurar** returns it to the active list. In this version the lock covers the project configuration; issues and the board are not yet locked when archiving.
- **Deleting** is a soft delete. Only the lead and the organization's owners or administrators can do it. You must type the project's exact name to confirm. The project no longer appears in any view and its key is freed. The interface offers no way to recover it. With purging enabled it is permanently removed after 30 days.

### What guests and viewers can do

- **Guest without explicit access:** does not see the project. It does not appear in lists, searches or favorites.
- **Guest with viewer role:** sees the project, watches and votes for issues, consults reports and exports. Does not create or change issues.
- **Viewer:** same as the guest with viewer role. A project administrator can grant additional permissions in the scheme, for example creating issues.

## Organizations and members

An organization groups people, teams, projects and catalogues. Each person has a role in the organization:

| Role | What they can do |
|---|---|
| **Owner** | Everything, including ownership transfer and the management of webhooks and audit. There is always at least one |
| **Administrator** | Manages members, invitations, catalogues, custom fields, statuses and templates. Acts as lead in all projects |
| **Member** | Sees open projects and works in their own. Can create projects if the organization's policy allows it |
| **Guest** | Only sees projects in which they have a direct role or one through a team. Does not create projects |

![Summary of the Acme organization](assets/guia/organizacion-resumen.webp)

*Organization summary: members, projects, teams and pending invitations.*

### Inviting a person

1. Go to **Organización > Invitaciones** (administrator or owner).
2. Type the email, choose the role and send the invitation.
3. The person opens the link (`/invite/<token>`), accepts the current legal documents and joins. If they have no account, they create it in that step.
4. You can resend or cancel a pending invitation. An expired or cancelled link stops working.

### Managing members

1. Go to **Organización > Miembros**.
2. Change a person's role with the selector in their row, or remove them from the organization.
3. To transfer ownership, the owner chooses another member in **Configuración > Zona de peligro** and confirms.
4. Anyone can leave an organization, except the last owner.

The **Teams** tab of the main menu lets you create teams and assign members (team role `maintainer` or `member`). A team can receive a role in one or several projects (see "Team access").

### Organization catalogues and fields

The administrator defines what all the organization's projects use:

- **Issue types, priorities and resolutions** (**Organización > Incidencias**): create, rename, reorder and change icon and color. There is exactly one epic-level type and one subtask-level type.
- **Custom fields** (**Organización > Campos**): types text, paragraph, number, date, date and time, select, multi-select, checkbox, user, link and labels. Each field is enabled per project and issue type (context), and can be mandatory.
- **Estados** (**Organización > Estados**): catalogue of statuses with their category (to do, in progress, done), reusable in workflows.
- **Audit** (**Organización > Auditoría**): see "Seguridad".

## Issues

![View of an issue](assets/guia/incidencia.webp)

*View of an issue: description, time, subtasks and details panel.*

![View of an issue with the dark theme](assets/guia/incidencia-oscuro.webp)

*The same issue with the dark theme (Mi perfil > Apariencia).*

### Types, priorities and resolutions

The types are those of the project template (epic, story, task, bug, subtask, and the bug tracking ones). Each type has a hierarchy level:

- **Epic:** groups stories and tasks.
- **Standard:** story, task, bug, etc. Can hang from an epic.
- **Subtask:** always hangs from a standard issue; cannot have children.

**Priority** orders urgency (by default: critical, high, medium and low). **Resolution** explains why an issue was finished (for example "Hecho"). Moving to a status of the "done" category assigns a resolution and reopening the issue removes it, according to the transition configuration.

### Creating and editing

1. Press **Create** in the header (or the `c` key) and choose the project and type.
2. Write the summary (mandatory, up to 255 characters) and the other fields: description, priority, assignee, start and due dates, story points, labels, components, versions and custom fields.
3. Save. The issue receives a key made of the project's key and a number, for example `CORE-12`. If you move it to another project, the previous key keeps working as an alias.

The fields the form shows and which are mandatory depend on the type and on the custom fields enabled in the project.

### Hierarchy: epic, story and subtask

In an issue's detail, the **Hierarchy** section lets you choose the epic or parent issue, and see and create the children. The progress bar of an epic or story counts the finished children.

### Links

A link joins two issues with a type. It is shown with the wording of each side:

| Type | From the source issue | From the target issue |
|---|---|---|
| blocks | blocks | is blocked by |
| relates | relates to | relates to |
| duplicates | duplicates | is duplicated by |
| clones | clones | is cloned by |
| causes | causes | is caused by |
| implements | implements | is implemented by |

Blocking links cannot form cycles. To create one: in the detail, **Links** section, choose the type and search for the target issue.

### Labels, components and versions

- **Labels:** free words with a color, per project. They are created by typing them and managed by the lead.
- **Components:** parts of the product (for example "API" or "Frontend"). Each component can have a component lead. The lead manages them in **Configuración > Componentes**.
- **Versions:** see "Versions and releases". An issue has affected versions and fix versions.

### Comments

1. Write the comment in the editor of the issue detail. It supports formatting (bold, lists, code).
2. To **mention** someone type `@` and choose the person. They receive a notice if they can read the comment.
3. To **reply** press Reply on a comment; replies are grouped under the original.
4. To **react** choose one of the reactions: thumbs up, heart, celebration, eyes, rocket or check mark. Press again to remove it.
5. An edited comment shows "edited" and keeps its previous revisions.
6. Deleting a comment leaves its place in the thread with a marker and empties the text. Who can delete depends on the project permissions.

**Internal comments:** when writing a comment, tick **Internal** and choose the minimum role that can read it (contributor or lead). A viewer or guest without that role does not see it or receive notices about it.

### Time tracking and estimates

The **Time** section of the detail shows the original estimate, the logged time and the remaining time.

1. Write the **original estimate** with the units `w` (weeks), `d` (days), `h` (hours) and `m` (minutes), for example `1w 2d 3h 30m`. A working week is 5 days and a working day 8 hours, unless the organization defines another workday.
2. To **log time**, press Log, write the duration (at most 3 days per entry), the start date and time (no more than one day in the future) and an optional description.
3. Choose how the remaining time changes: **automatic** (subtracts what was logged), **set** a value, **reduce** by an amount or **leave it as is**.
4. Edit or delete your entries; the lead can delete any.

**My timesheet** (`/timesheet`) shows your entries by day and week. In **Reportes** there is a summary of the project's time by person, issue or day.

### Cloning, moving and converting

- **Clone** (issue menu): creates a copy with its own summary ("Copy of ...") and a "clones" link to the original. Choose whether to copy attachments, links, subtasks and watchers.
- **Move to another project:** choose the target project. If the status, type or priority do not exist there, the screen asks you to assign an equivalent value. The issue keeps its history and its previous key as an alias.
- **Convert:** changes the type (for example from task to bug, or from task to subtask). Converting to a subtask asks you to choose the parent issue; converting a subtask to another type asks you to remove or change the parent.

### Bulk actions

In the issue list, select several with the checkboxes and use the action bar: **assign**, **change priority**, **change labels**, **change a field**, **run a transition**, **move** or **delete**. Up to 200 issues per operation are allowed. The result says which issues were changed and which were not (for example for lack of permission or a transition that is not allowed); the ones that cannot be changed do not stop the others.

### Exporting to CSV

In the list, press **Exportar** to download the issues of the current search as CSV (the file starts with a BOM so spreadsheets open it correctly, and it neutralizes cells starting with `=`, `+`, `-` or `@`). From the API: `GET /api/v1/projects/{project}/export/issues.csv` exports a project, and `/api/v1/issues/export` exports a search.

### Deleting and restoring

Deleting an issue is a soft delete: it disappears from every view. The lead can restore it (API `POST /issues/{id}/restore`). With purging enabled (see `docs/deployment.md`), after 30 days it is permanently removed.

## Workflows

A workflow defines a project's **statuses** and the **transitions** between them. Each template ships a workflow; the lead edits it in **Configuración > Flujo de trabajo** (`/projects/<key>/workflow`).

- **Statuses:** each has a name and a category: to do, in progress or done. The category decides where the issue is counted in boards and reports. There must be an initial status and all must be reachable.
- **Transitions:** a transition has a name ("Start"), one or several source statuses and a target status. The board and the status selector only offer the allowed transitions.
- **Conditions:** rules that decide who can see and run the transition: a person with a project role, the assignee, the reporter, a specific permission or a field with a value.
- **Validators:** rules checked when running it that can reject it with a message: mandatory field, mandatory comment, mandatory resolution, subtasks finished, assignee set.
- **Post functions:** actions run after the transition: assign the issue (to the reporter, to whoever runs it, to the lead or to nobody), set or remove the resolution, set a field, add a comment and emit an event.

### Editing the workflow

1. Open the editor and press **Templates** if you want to start from a template (Scrum, Kanban, task tracking, bug tracking).
2. Add, rename and reorder statuses. The organization's statuses can be reused.
3. In the transitions table, add one and choose source, target and its conditions, validators and post functions.
4. The editor validates the workflow before saving (initial status, existing targets, unreachable statuses).
5. If you remove a status that has issues, the editor asks you to **assign a target status** to those issues; without that step it does not save.
6. **Reset** returns the workflow to the project template's.

Only the lead edits the workflow. A viewer can only change the status of an issue they are assigned to, and only if the workflow allows it.

## Boards

The board (`/projects/<key>/board`) shows one column per group of statuses. Drag a card to another column to run the transition; if the workflow needs data (resolution, comment), a dialog opens.

![Board of a Scrum project](assets/guia/tablero.webp)

*Board of a Scrum project with the active sprint and its columns.*

![Board with the dark theme](assets/guia/tablero-oscuro.webp)

*The board with the dark theme.*

- **Columns:** the lead creates, renames, reorders and assigns statuses to each in the board configuration panel.
- **WIP limit:** maximum number of cards in a column. With the limit full the column accepts no more and the API answers 409. It is changed in the column header.
- **Swimlanes:** group cards into rows by **assignee**, **epic**, **story (subtasks under their parent)** or by **query** (each lane is a CoreQL query). Choose the grouping in the board selector. Lanes can be collapsed.
- **Quick filters:** buttons above the board, each one a CoreQL query (for example "Mis incidencias": `assignee = currentUser()`). Activate one or several to narrow the cards; the lead creates them in the configuration panel. New boards come with "Mis incidencias", "Sin asignar" and "High priority".
- **Multiple boards:** a project can have more than one board with its own configuration (estimation in points or in time, card fields).

## Kanban boards

Kanban boards are light boards for teams that do not need projects, issues or workflows. They belong to the active organization and are separate from the project boards above. Open the **Kanban** page (`/workspace/kanban`) to see the boards you can access. Each board has lists side by side, and each list holds cards that you can move between lists.

The access rules below are the ones the server enforces.

### Creating a board

On the Kanban page, press **Nuevo tablero**. Guests cannot create boards. The form has:

- **Nombre**: required, up to 120 characters.
- **Descripción**: up to 2000 characters.
- **Plantilla**: only when creating. **Sin plantilla** or one of the five layouts below. A template only sets the lists the board starts with.
- **Quién puede verlo**: **Toda la organización puede verlo** or **Solo los miembros del tablero** (see Visibility and roles).
- **Color**: Azul, Celeste, Verde, Lima, Amarillo, Naranja, Rojo, Rosa, Morado or Negro. The same colors are used for labels.

Press **Crear tablero**. The creator becomes the owner of the board. The built-in templates are:

| Template | Starting lists |
| --- | --- |
| **Tareas del equipo** | Por hacer, En curso, Hecho |
| **Sprint ligero** | Pendiente, Esta semana, En curso, Hecho |
| **Seguimiento de clientes** | Prospectos, Contactados, Propuesta enviada, Cerrados |
| **Plan de contenidos** | Ideas, Redactando, Revisión, Publicado |
| **Incorporación de personal** | Antes de empezar, Primera semana, Primer mes, Completado |

Boards marked **Privado** on the Kanban page are private. Press **Ver archivados** to list archived boards instead; the button then reads **Ver activos**.

### Visibility and roles

A board is either visible to the whole organization or private. Access is then given by its role on the board:

| Role | Can |
| --- | --- |
| **Lector** | see the board, its cards and its members; change nothing |
| **Editor** | add, rename, move, archive and delete cards, and their labels, people, due dates, checklists, comments and files; add, rename, move and archive lists |
| **Propietario** | everything an editor can do, plus the **Ajustes** dialog (rename, archive or delete the board) and **Miembros** |

How the role is set:

- On a board visible to the organization, organization owners and administrators are **Propietario**, members see it as at least **Lector**, and a higher role on the board still applies. Guests see it only with the role given on the board.
- On a private board, only people with a role on the board have access. Being an organization owner or administrator does not give access by itself.

A viewer sees the notice **Puedes ver este tablero, pero no modificarlo.** Archived boards show **Este tablero está archivado.** and cannot be changed.

**Miembros** lists the people with a role on the board. Only owners change it:

1. Choose a person in **Añadir una persona**. Only people who can see the board are listed.
2. Choose a role. It defaults to **Editor**.
3. Press **Añadir**.

To change a role, use the select next to the name; to remove a person, press the cross next to them. The board always keeps at least one owner. On an organization-wide board the dialog reminds you that editing needs the editor role.

Only editors comment. See Comments below for who can edit or delete a comment.

### Lists

- **Add:** type the name in **Nueva lista y Enter** at the end of the board and press Enter. A board holds up to 100 lists.
- **Rename:** press the pencil button on the list header. Enter or leaving the field saves the name; Escape cancels.
- **Reorder:** drag the list by its header.
- **Archive:** press the box button **Archivar la lista** on the header. The list leaves the board and can be restored from **Archivados**.

Lists cannot be deleted from the interface; archiving is the way to remove them from view.

### Cards

- **Add:** press **Añadir tarjeta** at the bottom of a list, type the title in **Título y Enter** and press Enter. Titles have up to 200 characters, and a list holds up to 1000 cards.
- **Open:** click a card. The panel is titled **Editar tarjeta**, or **Tarjeta** for viewers.
- **Save:** the title (200 characters), the description (up to 10000 characters) and the list, chosen in the **Lista** field, are saved with **Guardar**. Labels, people, due date, completion, checklists, files and comments are saved as you change them.
- **Archive:** **Archivar** in the panel. Archived cards are restored from **Archivados**.
- **Delete:** **Eliminar** in the panel. A confirmation dialog says the card will be deleted and cannot be recovered.

Cards show small marks: the due date (in red and with **(vencida)** when it has passed and the card is not completed), a description icon, the checklist progress, the number of files, comments and people assigned.

### Drag and drop

Editors drag a card to another list or to another position in the same list, and drag lists by their header. The move appears at once and the server then confirms it. Viewers cannot drag anything. Moves do not check for conflicts: the last change wins.

### Labels

Labels belong to the board. In the card panel, section **Etiquetas**:

- Press a label to add it to the card, or to remove it. A check mark shows the labels on the card.
- To create one, type a name in **Etiqueta nueva**, choose a color and press **Crear etiqueta**.
- The cross next to a label deletes it from the board and from every card, immediately and without confirmation.

### People

Section **Responsables** of the card panel. Choose a person in **Añadir responsable**; the list only offers people who can see the board. Press the cross next to a name to remove it. **Nadie todavía.** means nobody is assigned.

### Due date and completion

Section **Fecha límite**. Pick a date in the field; it is saved when the picker closes or the field loses focus. Tick **Completada** when the card is done; a completed card is never shown as overdue.

### Checklists

Section **Listas de tareas** of the card panel:

1. Type a title in **Nueva lista de tareas y Enter** (up to 120 characters) and press Enter.
2. In that checklist, type an item in **Nueva tarea y Enter** (up to 500 characters) and press Enter.
3. Tick an item when it is done. Each checklist shows its progress, for example `2/3`.

Remove an item or a whole checklist with its cross or trash button. These buttons delete at once, without confirmation.

### Comments

Section **Comentarios** of the card panel. Write in **Escribe un comentario** (up to 2000 characters) and press **Comentar**.

- Authors edit their own comment with **Editar**, then **Guardar comentario** or **Cancelar**.
- Authors delete their own comment with **Borrar**. Board owners can delete any comment with **Borrar**.
- A comment whose author account was deleted shows **Cuenta eliminada** as its author.

### Attachments

Section **Adjuntos** of the card panel. Press **Adjuntar archivo** to choose a file. A file can be up to 10 MB, and a card holds up to 50 files; the server refuses anything beyond these limits. Anyone who can see the board can download a file by clicking its name; it is always saved as a file. Editors remove a file with its trash button.

### Archiving and deleting

- **Cards and lists:** archiving hides them from the board. **Archivados** (in the board header) lists archived lists as **Lista: <name>** and archived cards with their list name. Press **Recuperar** to bring one back. Editors can restore them.
- **Boards:** owners open **Ajustes** and press **Archivar**. An archived board is read-only; press **Recuperar** in the same dialog to reopen it.
- **Deleting a board:** owners open **Ajustes** and press **Eliminar**. The confirmation says the board will be deleted and cannot be recovered. This removes the whole board.

### Board header

- **Tableros**: back to the Kanban page.
- **Miembros**: people and roles on the board (owners change them).
- **Archivados**: archived lists and cards.
- **Actividad**: the history of the board.
- **Exportar**: downloads the board.
- **Ajustes**: rename, archive or delete the board; owners only.

### History

**Actividad** shows what happened on the board, newest first: lists and cards created, renamed, moved, archived, restored or deleted, due dates and people changed, comments, and files added or removed. Each entry shows who did it; deleted accounts show **Cuenta eliminada**. The board keeps the last 100 entries.

### Export

**Exportar** downloads a JSON file named after the board, for example `Roadmap.json`. It contains the lists, the cards (including archived ones), the labels and the checklists. It does not contain people, comments or files.

## Backlog and sprints

Only projects with the Scrum template have sprints.

### Backlog

`/projects/<key>/backlog` lists the issues by priority order, with the planned sprints and the active one at the top. Drag an issue to reorder it or to take it into a sprint. A contributor can order the backlog; the lead manages the sprints.

![Backlog with the project's issues](assets/guia/backlog.webp)

*Backlog: issues in priority order and planned sprints.*

### Starting a sprint

1. Press **Crear sprint** and write name, goal and dates.
2. Drag the issues into the sprint.
3. Press **Iniciar sprint**. A snapshot of what was committed (issues and points) is saved. There can only be one active sprint per board.

### Completing a sprint

1. In the active sprint press **Complete**.
2. Choose where unfinished issues go: **backlog**, another **planned sprint**, or **a new sprint** (with its own name or the next in the numbering).
3. Confirm. The operation is atomic: if something fails, nothing changes. Each issue is recorded as completed or not completed with its points at that moment, and the sprint stores the committed and completed points.

### Sprint report

`/projects/<key>/sprints/<id>/report` shows what was committed, completed, not completed and added or removed during the sprint, with the points of each group. It is available for active (partial) and closed sprints. Burndown and velocity are explained in "Reports".

## Versions and releases

Versions group the issues that arrive in a release. They are managed in **Configuración > Versiones** (`/projects/<key>/versions`).

1. Create a version with a name (unique in the project), planned start and release dates and a description.
2. On each issue choose the **fix version** (in which it will be resolved) and the **affected versions** (in which it happens).
3. The version card shows progress: issues and points by category (to do, in progress, done).
4. Press **Release**. If unfinished issues remain, choose what to do: leave them, move them to another unreleased version or create the next version and move them there. Releasing emits the `version.released` event.
5. **Release notes** (`GET /versions/{id}/notes`) generates a Markdown text with the version's issues grouped by type.
6. **Archive** hides a version that is no longer used.

Requires the manage versions permission (lead by default).

## Search and CoreQL

The global search in the header (shortcut `/` or `Ctrl+K`) finds projects and issues by text. The **issue navigator** (`/issues`) also lets you search with **CoreQL**, a query language.

![Advanced search with a CoreQL query](assets/guia/busqueda-coreql.webp)

*Advanced search: a CoreQL query and its results.*

### Grammar

```
query     := [ condition ] [ ORDER BY field [ASC|DESC] { , field [ASC|DESC] } ]
condition := expression { OR expression }
expression := term { AND term }
term      := NOT term | ( condition ) | clause
clause    := field operator value
           | field IN ( value, ... )  |  field NOT IN ( value, ... )
           | field IS EMPTY  |  field IS NOT EMPTY   (also NULL)
```

- Keywords (`AND`, `OR`, `NOT`, `IN`, `IS`, `EMPTY`, `ORDER BY`, `ASC`, `DESC`) and field names are not case-sensitive.
- Values with spaces go in quotes: `status = "En curso"`.
- Custom fields are written `cf[key]`.
- Operators: `=`, `!=`, `>`, `>=`, `<`, `<=`, `~` (contains) and `!~` (does not contain). Text supports `=`, `!=`, `~`, `!~`; numbers and dates support comparisons; the other types support `=`, `!=`, `IN` and `IS`.
- Dates: `2026-11-30`, or relative such as `-7d`, `+3d`, `1M`.

### Fields

| Type | Fields |
|---|---|
| Text | `key`, `summary`, `description`, `comment`, `text` (searches summary, description and comments) |
| Catalogues | `project`, `issuetype` (or `type`), `status`, `statusCategory`, `resolution`, `priority` |
| People | `assignee`, `reporter`, `creator`, `watcher` |
| Multiple values | `labels`, `component`, `fixVersion`, `affectedVersion`, `sprint` |
| Hierarchy | `epic`, `parent` |
| Dates | `created`, `updated`, `resolved`, `due`, `start` |
| Numbers | `votes`, `storyPoints`, `originalEstimate`, `remainingEstimate`, `timeSpent` |
| Others | `flagged` (yes or no) and the custom fields `cf[...]` |

You can sort by: `project`, `key`, `issuetype`, `status`, `statusCategory`, `resolution`, `priority`, `assignee`, `reporter`, `creator`, `summary`, the dates and the numbers.

### Functions

| Function | Returns |
|---|---|
| `currentUser()` | The person querying |
| `membersOf("team")` | The members of a team |
| `now()` | The current instant |
| `startOfDay()`, `endOfDay()`, `startOfWeek()`, `endOfWeek()`, `startOfMonth()`, `endOfMonth()` | Period boundaries; accept an offset, for example `startOfDay(-7d)` |
| `openSprints()`, `closedSprints()`, `futureSprints()` | Sprints by status |
| `releasedVersions()`, `unreleasedVersions()` | Versions by status |
| `currentProject()` | The project you are in |

### Examples

```
assignee = currentUser() AND statusCategory != done ORDER BY priority ASC, updated DESC
project = CORE AND type = Bug AND priority IN (High, Critical) AND resolution IS EMPTY
due < startOfDay() AND statusCategory != done
labels IN (urgent, infra) AND NOT status = "En revisión"
sprint IN openSprints() AND assignee IS EMPTY
fixVersion IN unreleasedVersions() AND created >= -30d
summary ~ "certificate" OR comment ~ "certificate"
cf[severity] = High
```

The navigator validates the query as you type: it underlines the error with its position and suggests fields, operators and values. A query that cannot be interpreted never runs a partial search. You only see issues from projects you have access to.

## Saved filters and subscriptions

A filter stores a CoreQL query, the columns and the order.

1. Write the query in `/issues` and press **Guardar filtro**; give it a name and description.
2. **Sharing:** open Share and choose with whom: people (can view or edit), teams, a project or the whole organization (view only).
3. **Subscribing:** open Subscription and choose the frequency (daily at a time, or weekly on a day). You receive by mail and in the application the issues that match the filter. Each person manages their own subscription.
4. From `/filters` you can view, open, rename and delete your filters and those shared with you. Filters can be used in dashboard gadgets and in webhooks.

## Personal notes

`/notes` is a private notepad: only you see your notes.

![Personal notes with labels and colors](assets/guia/apuntes.webp)

*My notes: pinned notes, colors and labels.*

1. Press **Nueva nota** (or the `n` key) and write a title, text and labels (up to 10, of 30 characters).
2. Choose a color and **pin** the important ones so they stay on top.
3. Link a note to an issue with the issue selector; from the issue you reach the note.
4. Filter by label or search by text. A title allows up to 120 characters and the text up to 20,000.

## Reports

In **Reportes** (`/projects/<key>/reports`) there are eleven reports. Almost all accept a date range (by default the last 30 days, maximum 366), an optional CoreQL filter and a grouping.

![Project report center](assets/guia/informes-centro.webp)

*Report center grouped by topic.*

![Sprint burndown report](assets/guia/informe-burndown.webp)

*A report: the sprint burndown with its parameters.*

![Burndown report with the dark theme](assets/guia/informe-burndown-oscuro.webp)

*The same report with the dark theme.*

| Report | What it shows |
|---|---|
| **Burndown** | Remaining work of the sprint against the ideal line. Needs start and end dates |
| **Burnup** | Completed work and total scope of the sprint over time |
| **Velocity** | Committed and completed points of the last closed sprints (6 by default, up to 20) |
| **Sprint report** | Summary of a specific sprint: completed, not completed, added and removed |
| **Cumulative flow** | Number of issues by status over time; detects bottlenecks |
| **Cycle time** (control) | Time each issue takes to reach done, with average and spread |
| **Created versus resolved** | Issues opened and closed per day, week or month |
| **Resolution time** | How long it takes to resolve what was created, by grouping |
| **Time tracking** | Estimated versus logged and remaining |
| **Workload** | Issues and pending time per assignee |
| **Version** | Progress of a version (you must choose which) |

Sprint reports ask you to choose the sprint. Charts have an equivalent table. If the filter covers too many issues, the report answers with a notice to narrow it. Viewers can consult reports.

## Dashboards and gadgets

A dashboard is a page of gadgets. **My summary** (`/dashboard`) is your default dashboard; in **Paneles** (`/dashboards`) you create more.

![Dashboard with gadgets](assets/guia/paneles.webp)

*A dashboard with gadgets: assigned issues, activity and a created versus resolved chart.*

1. Press **Crear panel**, name it and choose a column layout.
2. In the editor, add gadgets (up to 20), configure each one and drag them between columns.
3. Save. **Duplicate** creates a copy you can edit freely.

Available gadgets: assigned to me, created by me, filter results, issue statistics, pie chart, two-dimensional, created versus resolved, sprint burndown, activity stream, recent projects, favorites, text (Markdown) and upcoming calendar events.

**Sharing:** choose people, teams, a project or the organization, with **view** or **edit** permission. Whoever can only view does not change the dashboard.

## Roadmap

`/projects/<key>/roadmap` shows a timeline of the project.

![Roadmap with an epic on the timeline](assets/guia/hoja-de-ruta.webp)

*Roadmap: timeline with epics and sprints.*

- **Group by:** epic, version or sprint.
- **Filter:** all, open or finished.
- Epic bars use their start and due dates; if they have none, they are derived from their child issues. A bar without dates is shown as "unplanned".
- The manual order of epics is independent of the backlog (API `PUT /projects/{id}/roadmap/rank`). An epic's dates are edited in the issue itself.
- **Dependencies** between epics are drawn as arrows and come from blocking links.

## Calendar

`/calendar` shows your events and the project's, together with sprints, versions and issue due dates. There are month, week, day and agenda views.

![Calendar in week view](assets/guia/calendario-semana.webp)

*Calendar in week view with your own events.*

### Creating an event

1. Press **Nuevo evento** or click a cell.
2. Write title, start and end date and time (or tick **All day**), time zone, place, description and color.
3. Choose the **visibility**: private (only you and the guests), project (a project's members) or organization.
4. Add guests (up to 100). Each one answers: accept, decline, maybe or no answer.

### Recurring events

In **Repeat** choose daily, weekly (with weekdays), monthly (by date or by position, for example "the second Monday") or yearly, with an interval and an end: never, after N times (up to 5000) or on a date. When editing or deleting an occurrence, choose whether it affects **only that occurrence** (kept as an exception or cancelled) or **the whole series**.

### ICS subscription

1. In the calendar open **Subscription** and press **Create link**.
2. Copy the private URL and add it as a calendar in your application (Google Calendar, Outlook, Apple). The link is only shown once.
3. The subscription includes the visible events of the previous 30 days and the next 90. **Rotating** the link invalidates the previous one.
4. To download a single file: **Export .ics** (`GET /api/v1/calendar/export.ics`).

## Notifications

The header bell shows unread notices. Mark them as read one by one or all at once.

### Real-time notices

Notices arrive instantly without reloading the page: the application keeps a read-only connection open with the server (`GET /api/v1/notifications/stream`) and the bell, the counter and the list update on their own. If the connection drops, the application reconnects by itself and recovers what you missed. If you open CoreLog in another tab, the previous connection is replaced and only one per session remains.

### New sign-in alert

Every time a new session is opened on your account you immediately receive a security notice (in the application and, depending on your preferences, by mail) with the sign-in date and two actions: **Ver mis sesiones** (takes you to **Mi perfil > Seguridad**) and **No fui yo**. If it was you, ignore it. If not, press **No fui yo**: that session is closed immediately and you are advised to change your password.

![New sign-in alert with the actions It wasn't me and View my sessions](assets/guia/alerta-nuevo-inicio-de-sesion.webp)

*The alert appears instantly in the open session when the account signs in from another device.*

### What notifies and whom

A **notification scheme** decides, for each event, whom to notify and through which channel (in the application, by mail or both). The events are: issue created, assigned, commented, mentioned, transitioned, resolved or updated; comment edited; time logged; version released; sprint started or completed; and filter subscription. The recipients can be the reporter, the assignee, the watchers, the project lead, the component lead, the mentioned people, the author of a comment being replied to, a person, a team or a project role.

![Editor of the project's notification scheme](assets/guia/esquema-de-notificaciones.webp)

*Project notification scheme: rows inherited from the organization and customizable.*

- **Default scheme:** notifies in the application the assignee, anyone mentioned and the author of a comment being replied to.
- **Organization scheme:** replaces the default event by event. It is edited in **Administración > Organización > Notificaciones** (`/admin/organization/notifications`); also through the API: `GET`/`PUT /organizations/{org}/notification-scheme`.
- **Project scheme:** replaces the organization's event by event. It is edited in **Proyecto > Configuración > Notificaciones**; also through the API: `GET`/`PUT /projects/{project}/notification-scheme`.

Whoever comments or changes something receives no notice of their own actions, unless they enable that preference.

### Personal preferences

In **Mi perfil > Notificaciones** (`/profile/notifications`) each person decides:

1. **In the application:** whether notices are stored in the bell.
2. **Mail:** **immediate** (one mail per notice), **daily digest** (a single mail with all the day's notices, at the time the administrator configures) or **off**. It only affects the events the scheme sends by mail.
3. **My own actions:** also receive notices of what you do.

![Account notification preferences](assets/guia/preferencias-de-notificacion.webp)

*Personal notification preferences.*

Mails go out through a queue with retries. Platform administrators see the queue and failed deliveries in **Administración > Cola de correo** and can retry one; scheduled jobs (digest, purge, subscriptions) are seen in **Administración > Trabajos programados**.

![Platform mail queue](assets/guia/plataforma-bandeja-de-correo.webp)

*Mail queue (platform administrators); addresses are shown masked.*

![Platform scheduled jobs](assets/guia/plataforma-tareas-programadas.webp)

*Scheduled jobs and the result of their last run.*

## Automation

Automation rules run actions when something happens in a project. The lead manages them in **Proyecto > Configuración > Automatización** (list of rules with their state, and a builder to create or edit each rule: choose the trigger, add conditions and actions, and enable or disable the rule). Each rule shows its run history. They are also available through the API (`/projects/{project}/automation-rules`).

![List of a project's automation rules](assets/guia/automatizacion-reglas.webp)

*A project's automation rules.*

![Automation rule builder](assets/guia/automatizacion-constructor.webp)

*Rule builder: when, only if and then, with smart values.*

A rule has a **trigger** ("when"), **conditions** ("if", all must hold, up to 10) and **actions** ("then", from 1 to 10).

### Triggers

| Trigger | When it fires |
|---|---|
| `issue_created` | An issue is created |
| `issue_updated` | An issue is edited; optionally only if a specific field changes (`field`) |
| `issue_transitioned` | The status changes; optionally from one status (`from`) to another (`to`) |
| `comment_added` | A comment is added |
| `sprint_started`, `sprint_completed` | A sprint's state changes |
| `scheduled` | Every `every_minutes` (from 5 minutes to 7 days); the rule acts on each issue (maximum 50) that matches the CoreQL query `query` |

### Conditions

`query` (the issue matches a CoreQL query), `field_equals` and `field_in` (a field equals or is among several values), `actor_role` (the person who caused the event has a role) and `issue_type`.

### Actions

| Action | What it does |
|---|---|
| `transition_issue` | Changes the status (`status`) respecting the workflow |
| `assign_issue` | Assigns to a person, the reporter, the lead or in turns (`round_robin` among a team) |
| `set_field` | Changes a field |
| `add_comment` | Adds a comment |
| `add_label`, `remove_label` | Adds or removes a label |
| `create_subtask` | Creates a subtask with the text as summary |
| `send_webhook` | Sends an HTTP request to a public URL |
| `send_notification` | Notifies the user, assignee, reporter or lead |

### Smart values

Action texts accept `{{...}}` placeholders replaced at run time: `{{issue.key}}`, `{{issue.summary}}`, `{{issue.status}}`, `{{issue.priority}}`, `{{issue.type}}`, `{{actor.name}}`, `{{project.key}}`, `{{project.name}}`, `{{trigger.from}}`, `{{trigger.to}}` and `{{rule.name}}`. An unknown placeholder makes the rule impossible to save. Values are escaped and not evaluated again.

### Rule safety

To avoid loops, a rule fired by the effect of another rule stops after 5 chainings. Each rule is limited to 100 runs per hour. Every run is recorded (successful, skipped or failed) in `GET /automation-rules/{id}/runs`. A rule can be **disabled** without deleting it, and `POST /automation-rules/validate` checks a definition without saving it. If two people edit a rule at once, the second receives a conflict (409) and must reload.

## Webhooks

A webhook sends to an external URL every event it subscribes to. Organization owners and administrators manage them in **Administración > Organización > Webhooks** (`/admin/organization/webhooks`), or through the API (`/organizations/{org}/webhooks`). From the screen you create, edit, enable or disable, test, rotate the secret and review deliveries.

![List of the organization's webhooks](assets/guia/webhooks-lista.webp)

*Organization webhooks with their events and state.*

![Dialog to create a webhook](assets/guia/webhooks-dialogo.webp)

*Creating a webhook: address, events and optional project.*

1. Create the webhook with a name, a public `http` or `https` URL, the events and, if you wish, a CoreQL filter. Available events: `issue.created`, `issue.updated`, `issue.transitioned`, `issue.deleted`, `issue.restored`, `comment.created`, `sprint.started`, `sprint.completed` and `version.released` (or `*` for all). Private, local or internal URLs are rejected.
2. The response includes the **signing secret** (`whsec_...`) only once. Store it; `POST .../rotate-secret` generates a new one.
3. Send a test event with `POST .../test`.
4. Review deliveries with `GET .../deliveries` and resend one with `POST .../deliveries/{delivery}/redeliver`.

### Signature and headers

Each delivery is a `POST` with the JSON body and these headers:

| Header | Contents |
|---|---|
| `X-CoreLog-Event` | Event type (for example `issue.created`) |
| `X-CoreLog-Delivery` | Delivery identifier |
| `X-CoreLog-Timestamp` | Sending instant, in Unix seconds |
| `X-CoreLog-Signature` | `sha256=` followed by the hexadecimal HMAC-SHA256 of `<timestamp>.<body>` with the secret |

Always check the signature over the **unmodified body** and reject timestamps more than 5 minutes old.

```js
// Node.js
const crypto = require('crypto');
function verify(secret, timestamp, rawBody, signature) {
  const expected = 'sha256=' + crypto.createHmac('sha256', secret).update(`${timestamp}.${rawBody}`).digest('hex');
  const a = Buffer.from(expected), b = Buffer.from(signature);
  return a.length === b.length && crypto.timingSafeEqual(a, b);
}
```

```go
// Go
func verify(secret, timestamp string, body []byte, signature string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}
```

```python
# Python
import hmac, hashlib
def verify(secret: str, timestamp: str, body: bytes, signature: str) -> bool:
    mac = hmac.new(secret.encode(), timestamp.encode() + b"." + body, hashlib.sha256)
    return hmac.compare_digest("sha256=" + mac.hexdigest(), signature)
```

### Retries

Answer with a 2xx code in under 10 seconds. Otherwise CoreLog retries up to 6 attempts in total, waiting 1 minute, 5 minutes, 30 minutes, 2 hours and 12 hours between them. After the last attempt the delivery is left as `dead` and can be resent by hand. Process deliveries idempotently using `X-CoreLog-Delivery`.

## API tokens

A personal API token lets a script or integration use the API with your permissions, without a password.

![Personal access tokens](assets/guia/perfil-tokens.webp)

*Mi perfil > Tokens de acceso: only each token's prefix is shown.*

![Token list with revoked ones visible](assets/guia/perfil-tokens-revocados.webp)

*With **Mostrar tokens revocados** they appear dimmed with their revocation date.*

1. Go to **Mi perfil > Tokens de acceso** (`/profile/tokens`) and press **Crear token** with a name, the scope and, optionally, an expiry (maximum 366 days). Managing tokens requires a signed-in session (equivalent to `POST /api/v1/me/api-tokens`).
2. Copy the value (`cl_pat_...`): it is shown only once; the system stores only its fingerprint.
3. Use it as `Authorization: Bearer cl_pat_...`.
4. Revoke the token from the same list (equivalent to `DELETE /api/v1/me/api-tokens/{id}`). You can have up to 20 active tokens.
5. Revoked tokens do not appear in the list; enable **Mostrar tokens revocados** if you need to consult them (name, creation and revocation date).

| Scope | Allows |
|---|---|
| `read` | Queries (GET) |
| `write` | Queries and changes |
| `admin` | Like `write`; only for platform administrators |

A token can never do more than its owner and cannot be used to sign in, change passwords, manage sessions, two-step verification or other tokens (answers 403 `api_token.session_required`). A token with insufficient scope receives 403 `api_token.scope_insufficient`. Tokens have a per-minute request limit (429 when exceeded).

## Import and export

- **Import issues from CSV** (**Proyecto > Configuración > Importar**, step-by-step wizard; through the API: `POST /projects/{project}/import/csv`): upload the file (up to 10 MiB and 20,000 rows), review the suggested mapping of columns to fields (it recognizes the names of Jira exports and the Spanish equivalents) and start the import with `POST .../import/csv/{job}/start`. Importable fields: summary (mandatory), description, type, priority, status, assignee, reporter, labels, components, fix versions, start and due dates, points, parent and custom fields (`custom:<name>`). Check progress at `GET .../import/jobs/{job}`; rows with errors are downloaded from `.../errors.csv`.
- **Import from another tool** (Jira, Trello, Linear, Asana or ClickUp): upload the export file in the same step as a CSV and send the form field `source` with the tool name (`jira`, `trello`, `linear`, `asana` or `clickup`; without it the file is read as CoreLog CSV, and an unknown name is refused with 422). The file is converted to the CSV table of the import, so the mapping, dry run, start and error report are the same. Some rules of the conversion:
  - All the projects, boards or lists of the export go into the chosen project; the column **Proyecto de origen** keeps the name of each one. The original key is kept in **Clave original**.
  - Comments and attachment links are appended to the description under the headings "Comentarios de origen" and "Adjuntos de origen". Descriptions are cut at 100,000 characters.
  - Only the first assignee with an email is mapped, and the reporter when they have an email. People without an email keep their name in **Responsable original** or **Informador original**.
  - Types and priorities are mapped to the default catalog (epic, story, task, bug, subtask; critical, high, medium, low). Other values, the parent issue and the original status name are kept in columns that are not mapped (**Tipo original**, **Prioridad original**, **Padre original**, **Estado original**). They are not imported unless you map them by hand; the parent column does not resolve to an issue of CoreLog.
  - Statuses in progress or done are moved to "En curso" or "Hecho". If your workflow does not have those statuses, those rows fail with an error that names the status.
  - The preview lists in `warnings` everything that was skipped or kept in unmapped columns.
- **Export issues to CSV:** from the issue list, from **Proyecto > Configuración > Exportar** or through the API (see "Issues").
- **Full copy of a project in JSON** (**Proyecto > Configuración > Exportar**, or `GET /projects/{project}/export/project.json`): includes project, issues, comments, worklogs and links, with size limits (the `truncated` field warns if it was cut). Only the lead and administrators.
- **Export audit to CSV:** see "Seguridad".

![Import wizard: column mapping](assets/guia/importacion-mapeo.webp)

*CSV import, step 2: mapping columns to fields.*

![Project export page](assets/guia/exportacion.webp)

*Issue export and full project copy.*

## Security

### Two-step verification (2FA)

1. Go to **Mi perfil > Seguridad** and press **Activar la verificación en dos pasos**.
2. Scan the QR code with an authenticator application (or type the key manually) and enter the 6-digit code to confirm.
3. Save the **10 recovery codes**: they are shown only once and each works once.
4. At sign-in the 6-digit code (changes every 30 seconds) or a recovery one is requested. After 5 failed attempts or 5 minutes, you must start signing in again.
5. To disable it or regenerate the recovery codes, the password and a code are requested.

### Passwords

The password must have at least 10 characters combining three of: uppercase, lowercase, numbers and symbols (or 14 characters or more), at most 72 bytes, not contain the local part of your email and not be a very common password.

- **Changing the password:** in **Mi perfil > Seguridad** type the current one and the new one twice.
- **Recovering it:** at sign-in press "¿Olvidaste tu contraseña?", type the email and open the link that arrives by mail (it expires and works only once). The answer is the same whether or not the account exists. Resetting it closes the other sessions.

### Email verification

After registering, a mail with a verification link (`/verify-email`) arrives. You can request another from the sign-in screen. If the platform administrator requires a verified email, you cannot sign in until you verify it.

### Lockout after failed attempts

After 5 failed sign-in attempts on an account within 15 minutes, the account is locked for 15 minutes; each consecutive lockout doubles the wait, up to 24 hours. The screen shows the remaining time. There are also per-address rate limits on sign-in, registration, password recovery and phone verification (429).

### Sessions

In **Mi perfil > Seguridad** you see your open sessions (device and last activity). You can close one or **cerrar las demás sesiones**. If you see a session you do not recognize, close it and change the password; sign-ins from new devices also reach you as an alert (see "Notificaciones"). Deactivating your account (**Mi perfil > Privacidad**) closes all sessions.

![Open sessions in Mi perfil > Seguridad](assets/guia/perfil-seguridad-sesiones.webp)

*Open sessions: device, start and last activity.*

### Audit

The audit records who did what and when: role and permission changes, relevant sign-ins, 2FA, tokens, webhooks, deletions and configuration changes. Each entry has a readable description, the person, the address and the request identifier.

![Organization audit log](assets/guia/auditoria.webp)

*Organization audit with filters and per-entry detail.*

- **Organización > Auditoría** (owners and administrators): organization events, with filters by date, person, type and entity, and **CSV export**.
- **Organización > Auditoría de la plataforma** (platform administrators): every event.
- Records are kept `AUDIT_RETENTION_DAYS` days (365 by default).

## Privacy and personal data

In **Mi perfil > Privacidad** (`/profile/privacy`) you manage what CoreLog knows about you.

- **Name:** stored as first and last names, plus a display name you can change.
- **Consents:** CoreLog publishes legal documents (privacy policy, data processing, terms of use, cookies and communications). The first three are mandatory by default; **communications** is always optional. When registering or accepting an invitation you must accept the mandatory ones. When a new version of a mandatory document is published, you are asked to accept it at sign-in (or use is blocked until you accept it, depending on configuration). You can see what you accepted and when, and withdraw an optional consent.
- **Phone:** choose the country and type your number. To verify it: press Verify, receive a 6-digit code (valid 10 minutes, up to 5 attempts and up to 3 sends per hour) and type it. Changing the number removes the verification. With the development SMS provider, the code is not sent to any phone.
- **Deactivating the account:** closes all your sessions and blocks access. The password is requested.
- Platform administrators can publish legal documents and see people's consents in `/organization/legal`.

## Soft delete: what disappears and what does not

Many items are not erased immediately: they are marked as deleted and stop being shown (soft delete), which allows restoring them and keeping the history. This is the case for organizations, projects, issues, comments, notes, dashboards, events, rules, webhooks and others. Two details worth knowing:

- **Revoked API tokens** are hidden from the **Mi perfil > Tokens de acceso** list; a toggle shows them.
- **Estados** and **memberships** are still deleted permanently, without restore.

## Keyboard shortcuts

Shortcuts work outside text fields. Press `?` to see the list.

![Keyboard shortcuts window](assets/guia/atajos-de-teclado.webp)

*Shortcuts window (? key).*

![Command palette](assets/guia/paleta-de-comandos.webp)

*Command palette (Ctrl+K).*

| Shortcut | Action |
|---|---|
| `c` | Create issue |
| `/` or `Ctrl+K` (`Cmd+K` on Mac) | Open global search |
| `?` | Show the shortcuts |
| `n` | Quick notes |
| `g` then `i` | Go to Issues |
| `g` then `d` | Go to My summary |
| `g` then `p` | Go to Projects |
| `g` then `b` | Go to the board of the open project |

In a sequence (`g` and then another key) the second key must be pressed right away.

## Common tasks

### Assigning an issue

A contributor or lead assigns someone from their own team. The assigned person receives a notification.

### Planning and closing a sprint

1. As lead, create the sprint on the sprints screen with name, goal and dates.
2. Add issues from the backlog.
3. Start the sprint. If there is already another active one in the project, you must close it first.
4. When closing it, choose what to do with unfinished work: return it to the backlog or move it to a planned sprint of the same project.

### Changing a column's WIP limit

As lead, type the number in the column header field and press Enter or leave the field. Leave the field empty to remove the limit. The limit must be an integer greater than zero.

### Changing the status workflow

The lead opens **Configuración > Flujo de trabajo** and edits statuses and transitions in the editor (see "Workflows"). Each transition can be limited by role, assignee or other conditions. It is not possible to jump from a status to itself or to repeat a transition.

## Common errors

- **Forbidden:** you do not have the role the action requires. Ask a lead to change your role or to do the action.
- **Conflict (409):** the action is not valid in the current state. For example, the target column has its WIP limit full, the sprint is not planned, or there is already another active sprint.
- **Invalid data (422):** check the dates (YYYY-MM-DD format, and the end cannot be before the start) and the mandatory fields.
- **Not found (404):** the resource does not exist or does not belong to the indicated project.

## Regenerating the screenshots

The images of this guide (`docs/assets/guia/`) are generated with Playwright against a local installation with the sample data, so they can be redone when the interface changes:

1. Start the API and database with the sample data of the `e2e` scenario (owner account `owner@corelog.test`, platform administrator `admin@corelog.local` and the `acme` organization with the `SCRUM` project).
2. Serve the web application at `http://localhost:5173` (`sh scripts/dev-host.sh` inside `web/`) or give another address with `E2E_BASE_URL`.
3. Define the password of the sample accounts in `E2E_USER_PASSWORD` or in the `web/.env.e2e` file (not versioned).
4. From `web/`, run `npm run docs:screenshots`.

The screenshots are 1440x900 WebP with the light theme (some with the dark one) and weigh under 250 KB each. The run is independent of the regression tests: it is not part of `npm run e2e`. What a screenshot needs to create (a webhook, a rule, calendar events, a temporary account) is created through the API and removed at the end; the temporary account of the sign-in alert is deactivated at the end.
