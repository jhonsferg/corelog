import { defineMessages } from '@corelog/core';

type Labels = Readonly<Record<string, string>>;

/** Every text the rule builder shows: the form, the choice lists, the summary and the problems. */
export interface RuleTexts {
  readonly whenTitle: string;
  readonly ifTitle: string;
  readonly thenTitle: string;
  readonly optional: string;
  readonly summary: string;
  readonly trigger: string;
  readonly updatedField: string;
  readonly fromState: string;
  readonly toState: string;
  readonly anyState: string;
  readonly every: string;
  readonly scheduledQuery: string;
  readonly scheduledQueryAria: string;
  readonly noConditions: string;
  readonly condition: string;
  readonly conditionTypeAria: (n: number) => string;
  readonly conditionQueryAria: (n: number) => string;
  readonly moveUpCondition: string;
  readonly moveDownCondition: string;
  readonly removeCondition: string;
  readonly up: string;
  readonly down: string;
  readonly remove: string;
  readonly field: string;
  readonly equalsTo: string;
  readonly oneOf: string;
  readonly issueTypes: string;
  readonly typesPlaceholder: string;
  readonly actorRole: string;
  readonly coreqlQuery: string;
  readonly addCondition: string;
  readonly action: string;
  readonly actionTypeAria: (n: number) => string;
  readonly moveUpAction: string;
  readonly moveDownAction: string;
  readonly removeAction: string;
  readonly targetStatus: string;
  readonly assignTo: string;
  readonly person: string;
  readonly choosePerson: string;
  readonly team: string;
  readonly chooseTeam: string;
  readonly newValue: string;
  readonly comment: string;
  readonly subtaskSummary: string;
  readonly label: string;
  readonly urlLabel: string;
  readonly urlPlaceholder: string;
  readonly notifyTo: string;
  readonly message: string;
  readonly smartGroup: string;
  readonly insert: string;
  readonly insertChip: (label: string) => string;
  readonly addAction: string;

  readonly triggerLabels: Labels;
  readonly conditionLabels: Labels;
  readonly actionLabels: Labels;
  readonly comparableLabels: Labels;
  readonly settableLabels: Labels;
  readonly updatedLabels: Labels;
  readonly roleLabels: Labels;
  readonly assignLabels: Labels;
  readonly notifyLabels: Labels;
  readonly smartLabels: Labels;

  readonly sentences: {
    readonly issueCreated: string;
    readonly issueUpdated: string;
    readonly updatedField: (field: string) => string;
    readonly transitionFromTo: (from: string, to: string) => string;
    readonly transitionTo: (to: string) => string;
    readonly transitionFrom: (from: string) => string;
    readonly transitionAny: string;
    readonly commentAdded: string;
    readonly sprintStarted: string;
    readonly sprintCompleted: string;
    readonly scheduled: (minutes: string, query: string) => string;
    readonly queryCondition: (query: string) => string;
    readonly fieldEquals: (field: string, value: string) => string;
    readonly fieldIn: (field: string, values: string) => string;
    readonly actorRole: (role: string) => string;
    readonly issueType: (values: string) => string;
    readonly transitionIssue: (status: string) => string;
    readonly assignIssue: (who: string) => string;
    readonly setField: (field: string, value: string) => string;
    readonly addComment: (text: string) => string;
    readonly addLabel: (label: string) => string;
    readonly removeLabel: (label: string) => string;
    readonly createSubtask: (text: string) => string;
    readonly sendWebhook: (url: string) => string;
    readonly sendNotification: (who: string, text: string) => string;
    readonly whoReporter: string;
    readonly whoAssignee: string;
    readonly whoLead: string;
    readonly whoRoundRobin: string;
    readonly ifClause: (conditions: string) => string;
    readonly thenClause: (actions: string) => string;
    readonly listAnd: string;
    readonly listOr: string;
  };

  readonly problems: {
    readonly nameRequired: string;
    readonly nameTooLong: (max: number) => string;
    readonly intervalRange: (min: number, max: number) => string;
    readonly scheduledQueryRequired: string;
    readonly conditionsMax: (max: number) => string;
    readonly coreqlRequired: string;
    readonly valueRequired: string;
    readonly valuesRequired: string;
    readonly typesRequired: string;
    readonly actionRequired: string;
    readonly actionsMax: (max: number) => string;
    readonly targetStatusRequired: string;
    readonly personRequired: string;
    readonly teamRequired: string;
    readonly labelRequired: string;
    readonly labelTooLong: (max: number) => string;
    readonly webhookUrl: string;
    readonly textRequired: string;
    readonly textTooLong: (max: number) => string;
    readonly unknownSmart: string;
    readonly unclosedBraces: string;
  };
}

export const RULE_TEXTS_ES: RuleTexts = {
  whenTitle: 'Cuándo',
  ifTitle: 'Solo si',
  thenTitle: 'Entonces',
  optional: 'opcional',
  summary: 'Resumen',
  trigger: 'Disparador',
  updatedField: 'Campo que cambia',
  fromState: 'Desde el estado',
  toState: 'Hasta el estado',
  anyState: 'Cualquiera',
  every: 'Repetir cada (minutos)',
  scheduledQuery: 'Incidencias que revisar (consulta CoreQL)',
  scheduledQueryAria: 'Consulta de las incidencias a revisar',
  noConditions: 'Sin condiciones, la regla se aplica cada vez que ocurre el disparador.',
  condition: 'Condición',
  conditionTypeAria: (n) => `Tipo de la condición ${n}`,
  conditionQueryAria: (n) => `Consulta de la condición ${n}`,
  moveUpCondition: 'Subir la condición',
  moveDownCondition: 'Bajar la condición',
  removeCondition: 'Quitar la condición',
  up: 'Subir',
  down: 'Bajar',
  remove: 'Quitar',
  field: 'Campo',
  equalsTo: 'Es igual a',
  oneOf: 'Es uno de (separados por coma)',
  issueTypes: 'Tipos de incidencia (separados por coma)',
  typesPlaceholder: 'Error, Tarea',
  actorRole: 'Rol de quien actúa',
  coreqlQuery: 'Consulta CoreQL',
  addCondition: 'Añadir condición',
  action: 'Acción',
  actionTypeAria: (n) => `Tipo de la acción ${n}`,
  moveUpAction: 'Subir la acción',
  moveDownAction: 'Bajar la acción',
  removeAction: 'Quitar la acción',
  targetStatus: 'Estado de destino',
  assignTo: 'Asignar a',
  person: 'Persona',
  choosePerson: 'Elige una persona',
  team: 'Equipo',
  chooseTeam: 'Elige un equipo',
  newValue: 'Nuevo valor',
  comment: 'Comentario',
  subtaskSummary: 'Resumen de la subtarea',
  label: 'Etiqueta',
  urlLabel: 'Dirección (http o https)',
  urlPlaceholder: 'https://ejemplo.com/aviso',
  notifyTo: 'Avisar a',
  message: 'Mensaje',
  smartGroup: 'Valores inteligentes',
  insert: 'Insertar:',
  insertChip: (label) => `Insertar ${label}`,
  addAction: 'Añadir acción',

  triggerLabels: {
    issue_created: 'Se crea una incidencia',
    issue_updated: 'Se actualiza una incidencia',
    issue_transitioned: 'Una incidencia cambia de estado',
    comment_added: 'Se añade un comentario',
    sprint_started: 'Empieza un sprint',
    sprint_completed: 'Termina un sprint',
    scheduled: 'Cada cierto tiempo',
  },
  conditionLabels: {
    field_equals: 'Un campo tiene un valor',
    field_in: 'Un campo es uno de varios valores',
    issue_type: 'La incidencia es de ciertos tipos',
    actor_role: 'Quien actúa tiene un rol',
    query: 'Cumple una consulta CoreQL',
  },
  actionLabels: {
    add_comment: 'Añadir un comentario',
    transition_issue: 'Cambiar de estado',
    assign_issue: 'Asignar la incidencia',
    set_field: 'Cambiar un campo',
    add_label: 'Añadir una etiqueta',
    remove_label: 'Quitar una etiqueta',
    create_subtask: 'Crear una subtarea',
    send_webhook: 'Enviar un webhook',
    send_notification: 'Enviar un aviso',
  },
  comparableLabels: {
    status: 'Estado',
    status_category: 'Categoría del estado',
    priority: 'Prioridad',
    type: 'Tipo',
    summary: 'Resumen',
    assignee: 'Responsable',
    reporter: 'Informador',
  },
  settableLabels: {
    summary: 'Resumen',
    description: 'Descripción',
    priority: 'Prioridad',
    story_points: 'Puntos de historia',
    due_date: 'Fecha de vencimiento',
  },
  updatedLabels: {
    '': 'Cualquier campo',
    summary: 'Resumen',
    description: 'Descripción',
    priority: 'Prioridad',
    assignee: 'Responsable',
    labels: 'Etiquetas',
  },
  roleLabels: {
    lead: 'Líder del proyecto',
    contributor: 'Colaborador',
    viewer: 'Observador',
    org_admin: 'Administrador de la organización',
  },
  assignLabels: {
    reporter: 'Quien informó la incidencia',
    lead: 'Líder del proyecto',
    user: 'Una persona concreta',
    round_robin: 'Reparto por turnos en un equipo',
  },
  notifyLabels: {
    assignee: 'Responsable',
    reporter: 'Informador',
    lead: 'Líder del proyecto',
    user: 'Una persona concreta',
  },
  smartLabels: {
    'issue.key': 'Clave',
    'issue.summary': 'Resumen',
    'issue.status': 'Estado',
    'issue.priority': 'Prioridad',
    'issue.type': 'Tipo',
    'actor.name': 'Quien actúa',
    'project.key': 'Clave del proyecto',
    'project.name': 'Proyecto',
    'trigger.from': 'Estado anterior',
    'trigger.to': 'Estado nuevo',
    'rule.name': 'Nombre de la regla',
  },

  sentences: {
    issueCreated: 'cuando se cree una incidencia',
    issueUpdated: 'cuando se actualice una incidencia',
    updatedField: (field) => `cuando cambie ${field} de una incidencia`,
    transitionFromTo: (from, to) => `cuando una incidencia pase de ${from} a ${to}`,
    transitionTo: (to) => `cuando una incidencia pase a ${to}`,
    transitionFrom: (from) => `cuando una incidencia salga de ${from}`,
    transitionAny: 'cuando una incidencia cambie de estado',
    commentAdded: 'cuando se añada un comentario',
    sprintStarted: 'cuando empiece un sprint',
    sprintCompleted: 'cuando termine un sprint',
    scheduled: (minutes, query) =>
      `cada ${minutes} minutos, para las incidencias que cumplan ${query}`,
    queryCondition: (query) => `cumple ${query}`,
    fieldEquals: (field, value) => `${field} es ${value}`,
    fieldIn: (field, values) => `${field} es ${values}`,
    actorRole: (role) => `quien actúa es ${role}`,
    issueType: (values) => `el tipo es ${values}`,
    transitionIssue: (status) => `pasar la incidencia a ${status}`,
    assignIssue: (who) => `asignarla a ${who}`,
    setField: (field, value) => `cambiar ${field} a ${value}`,
    addComment: (text) => `añadir el comentario ${text}`,
    addLabel: (label) => `añadir la etiqueta ${label}`,
    removeLabel: (label) => `quitar la etiqueta ${label}`,
    createSubtask: (text) => `crear la subtarea ${text}`,
    sendWebhook: (url) => `enviar un webhook a ${url}`,
    sendNotification: (who, text) => `avisar a ${who}: ${text}`,
    whoReporter: 'quien la informó',
    whoAssignee: 'su responsable',
    whoLead: 'la persona líder del proyecto',
    whoRoundRobin: 'un equipo por turnos',
    ifClause: (conditions) => `si ${conditions}`,
    thenClause: (actions) => `entonces ${actions}`,
    listAnd: ' y ',
    listOr: ' o ',
  },

  problems: {
    nameRequired: 'Escribe un nombre para la regla.',
    nameTooLong: (max) => `El nombre admite hasta ${max} caracteres.`,
    intervalRange: (min, max) =>
      `El intervalo va de ${min} minutos a ${max} (una semana).`,
    scheduledQueryRequired: 'Indica la consulta de las incidencias a revisar.',
    conditionsMax: (max) => `Máximo ${max} condiciones.`,
    coreqlRequired: 'Escribe la consulta CoreQL.',
    valueRequired: 'Indica el valor a comparar.',
    valuesRequired: 'Indica al menos un valor.',
    typesRequired: 'Indica al menos un tipo de incidencia.',
    actionRequired: 'Añade al menos una acción.',
    actionsMax: (max) => `Máximo ${max} acciones.`,
    targetStatusRequired: 'Indica el estado de destino.',
    personRequired: 'Elige la persona.',
    teamRequired: 'Elige el equipo.',
    labelRequired: 'Escribe la etiqueta.',
    labelTooLong: (max) => `La etiqueta admite hasta ${max} caracteres.`,
    webhookUrl: 'La dirección debe empezar por http o https.',
    textRequired: 'El texto es obligatorio.',
    textTooLong: (max) => `Admite hasta ${max} caracteres.`,
    unknownSmart: 'Hay un valor inteligente que no existe.',
    unclosedBraces: 'Hay llaves dobles sin cerrar.',
  },
};

export const RULE_TEXTS_EN: RuleTexts = {
  whenTitle: 'When',
  ifTitle: 'Only if',
  thenTitle: 'Then',
  optional: 'optional',
  summary: 'Summary',
  trigger: 'Trigger',
  updatedField: 'Field that changes',
  fromState: 'From status',
  toState: 'To status',
  anyState: 'Any',
  every: 'Repeat every (minutes)',
  scheduledQuery: 'Issues to check (CoreQL query)',
  scheduledQueryAria: 'Query of the issues to check',
  noConditions: 'Without conditions, the rule applies every time the trigger happens.',
  condition: 'Condition',
  conditionTypeAria: (n) => `Type of condition ${n}`,
  conditionQueryAria: (n) => `Query of condition ${n}`,
  moveUpCondition: 'Move condition up',
  moveDownCondition: 'Move condition down',
  removeCondition: 'Remove condition',
  up: 'Up',
  down: 'Down',
  remove: 'Remove',
  field: 'Field',
  equalsTo: 'Equals',
  oneOf: 'Is one of (comma separated)',
  issueTypes: 'Issue types (comma separated)',
  typesPlaceholder: 'Bug, Task',
  actorRole: 'Role of the actor',
  coreqlQuery: 'CoreQL query',
  addCondition: 'Add condition',
  action: 'Action',
  actionTypeAria: (n) => `Type of action ${n}`,
  moveUpAction: 'Move action up',
  moveDownAction: 'Move action down',
  removeAction: 'Remove action',
  targetStatus: 'Target status',
  assignTo: 'Assign to',
  person: 'Person',
  choosePerson: 'Choose a person',
  team: 'Team',
  chooseTeam: 'Choose a team',
  newValue: 'New value',
  comment: 'Comment',
  subtaskSummary: 'Subtask summary',
  label: 'Label',
  urlLabel: 'Address (http or https)',
  urlPlaceholder: 'https://example.com/notice',
  notifyTo: 'Notify',
  message: 'Message',
  smartGroup: 'Smart values',
  insert: 'Insert:',
  insertChip: (label) => `Insert ${label}`,
  addAction: 'Add action',

  triggerLabels: {
    issue_created: 'An issue is created',
    issue_updated: 'An issue is updated',
    issue_transitioned: 'An issue changes status',
    comment_added: 'A comment is added',
    sprint_started: 'A sprint starts',
    sprint_completed: 'A sprint ends',
    scheduled: 'Every so often',
  },
  conditionLabels: {
    field_equals: 'A field has a value',
    field_in: 'A field is one of several values',
    issue_type: 'The issue is of certain types',
    actor_role: 'The actor has a role',
    query: 'Matches a CoreQL query',
  },
  actionLabels: {
    add_comment: 'Add a comment',
    transition_issue: 'Change status',
    assign_issue: 'Assign the issue',
    set_field: 'Change a field',
    add_label: 'Add a label',
    remove_label: 'Remove a label',
    create_subtask: 'Create a subtask',
    send_webhook: 'Send a webhook',
    send_notification: 'Send a notification',
  },
  comparableLabels: {
    status: 'Status',
    status_category: 'Status category',
    priority: 'Priority',
    type: 'Type',
    summary: 'Summary',
    assignee: 'Assignee',
    reporter: 'Reporter',
  },
  settableLabels: {
    summary: 'Summary',
    description: 'Description',
    priority: 'Priority',
    story_points: 'Story points',
    due_date: 'Due date',
  },
  updatedLabels: {
    '': 'Any field',
    summary: 'Summary',
    description: 'Description',
    priority: 'Priority',
    assignee: 'Assignee',
    labels: 'Labels',
  },
  roleLabels: {
    lead: 'Project lead',
    contributor: 'Contributor',
    viewer: 'Viewer',
    org_admin: 'Organization administrator',
  },
  assignLabels: {
    reporter: 'Whoever reported the issue',
    lead: 'Project lead',
    user: 'A specific person',
    round_robin: 'Round robin within a team',
  },
  notifyLabels: {
    assignee: 'Assignee',
    reporter: 'Reporter',
    lead: 'Project lead',
    user: 'A specific person',
  },
  smartLabels: {
    'issue.key': 'Key',
    'issue.summary': 'Summary',
    'issue.status': 'Status',
    'issue.priority': 'Priority',
    'issue.type': 'Type',
    'actor.name': 'Actor',
    'project.key': 'Project key',
    'project.name': 'Project',
    'trigger.from': 'Previous status',
    'trigger.to': 'New status',
    'rule.name': 'Rule name',
  },

  sentences: {
    issueCreated: 'an issue is created',
    issueUpdated: 'an issue is updated',
    updatedField: (field) => `${field} of an issue changes`,
    transitionFromTo: (from, to) => `an issue moves from ${from} to ${to}`,
    transitionTo: (to) => `an issue moves to ${to}`,
    transitionFrom: (from) => `an issue leaves ${from}`,
    transitionAny: 'an issue changes status',
    commentAdded: 'a comment is added',
    sprintStarted: 'a sprint starts',
    sprintCompleted: 'a sprint ends',
    scheduled: (minutes, query) =>
      `every ${minutes} minutes, for the issues that match ${query}`,
    queryCondition: (query) => `matches ${query}`,
    fieldEquals: (field, value) => `${field} is ${value}`,
    fieldIn: (field, values) => `${field} is ${values}`,
    actorRole: (role) => `the actor is ${role}`,
    issueType: (values) => `the type is ${values}`,
    transitionIssue: (status) => `move the issue to ${status}`,
    assignIssue: (who) => `assign it to ${who}`,
    setField: (field, value) => `change ${field} to ${value}`,
    addComment: (text) => `add the comment ${text}`,
    addLabel: (label) => `add the label ${label}`,
    removeLabel: (label) => `remove the label ${label}`,
    createSubtask: (text) => `create the subtask ${text}`,
    sendWebhook: (url) => `send a webhook to ${url}`,
    sendNotification: (who, text) => `notify ${who}: ${text}`,
    whoReporter: 'whoever reported it',
    whoAssignee: 'its assignee',
    whoLead: 'the project lead',
    whoRoundRobin: 'a team in round robin',
    ifClause: (conditions) => `if ${conditions}`,
    thenClause: (actions) => `then ${actions}`,
    listAnd: ' and ',
    listOr: ' or ',
  },

  problems: {
    nameRequired: 'Write a name for the rule.',
    nameTooLong: (max) => `The name allows up to ${max} characters.`,
    intervalRange: (min, max) =>
      `The interval goes from ${min} minutes to ${max} (one week).`,
    scheduledQueryRequired: 'Enter the query of the issues to check.',
    conditionsMax: (max) => `At most ${max} conditions.`,
    coreqlRequired: 'Write the CoreQL query.',
    valueRequired: 'Enter the value to compare.',
    valuesRequired: 'Enter at least one value.',
    typesRequired: 'Enter at least one issue type.',
    actionRequired: 'Add at least one action.',
    actionsMax: (max) => `At most ${max} actions.`,
    targetStatusRequired: 'Enter the target status.',
    personRequired: 'Choose the person.',
    teamRequired: 'Choose the team.',
    labelRequired: 'Write the label.',
    labelTooLong: (max) => `The label allows up to ${max} characters.`,
    webhookUrl: 'The address must start with http or https.',
    textRequired: 'The text is required.',
    textTooLong: (max) => `Allows up to ${max} characters.`,
    unknownSmart: 'There is a smart value that does not exist.',
    unclosedBraces: 'There are unclosed double braces.',
  },
};

export const RULE_BUILDER_MESSAGES = defineMessages(RULE_TEXTS_ES, RULE_TEXTS_EN);
