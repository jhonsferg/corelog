import { WorkflowRule } from '../models/workflow.model';
import { defineMessages } from '../i18n/language.service';

export type RuleKind = 'condition' | 'validator' | 'postFunction';

export interface RuleOption {
  readonly value: string;
  readonly label: string;
}

/** Kind of control that edits one parameter of a rule. */
export type RuleParamControl =
  'roles' | 'permission' | 'field' | 'text' | 'textarea' | 'assignTarget' | 'resolution';

export interface RuleParamSpec {
  readonly key: string;
  readonly label: string;
  readonly control: RuleParamControl;
  readonly help?: string;
  readonly placeholder?: string;
}

export interface RuleSpec {
  readonly type: string;
  readonly kind: RuleKind;
  readonly label: string;
  readonly description: string;
  readonly params: readonly RuleParamSpec[];
}

export interface RuleSpecTexts {
  readonly label: string;
  readonly description: string;
}

export interface RuleParamTexts {
  readonly label: string;
  readonly help?: string;
}

/** Every text of the rule editor. Spanish gives the shape. */
export interface RuleTexts {
  readonly projectRoles: readonly RuleOption[];
  readonly assignTargets: readonly RuleOption[];
  readonly permissions: readonly RuleOption[];
  readonly standardFields: readonly RuleOption[];
  /** Keyed by rule type. */
  readonly rules: Readonly<Record<string, RuleSpecTexts>>;
  /** Keyed by parameter key. */
  readonly params: Readonly<Record<string, RuleParamTexts>>;
  readonly customField: string;
  readonly unknownRuleType: string;
  readonly chooseRole: string;
  readonly indicate: (label: string) => string;
}

export const RULE_MESSAGES = defineMessages<RuleTexts>(
  {
    projectRoles: [
      { value: 'lead', label: 'Líder' },
      { value: 'contributor', label: 'Colaborador' },
      { value: 'viewer', label: 'Observador' },
    ],
    assignTargets: [
      { value: 'reporter', label: 'Quien reportó la incidencia' },
      { value: 'current_user', label: 'Quien ejecuta la transición' },
      { value: 'lead', label: 'El líder del proyecto' },
      { value: 'unassigned', label: 'Nadie (sin responsable)' },
    ],
    permissions: [
      { value: 'edit_issue', label: 'Editar incidencias' },
      { value: 'assign_issue', label: 'Asignar incidencias' },
      { value: 'transition_issue', label: 'Cambiar de estado' },
      { value: 'comment_issue', label: 'Comentar' },
      { value: 'move_cards', label: 'Mover tarjetas' },
      { value: 'manage_sprints', label: 'Gestionar sprints' },
      { value: 'manage_workflow', label: 'Gestionar el flujo de trabajo' },
      { value: 'manage_members', label: 'Gestionar miembros' },
      { value: 'edit_project', label: 'Editar el proyecto' },
    ],
    standardFields: [
      { value: 'story_points', label: 'Puntos de historia' },
      { value: 'due_date', label: 'Fecha de vencimiento' },
      { value: 'start_date', label: 'Fecha de inicio' },
      { value: 'flagged', label: 'Marcada' },
    ],
    rules: {
      user_in_role: {
        label: 'Quien ejecuta tiene un rol',
        description: 'Solo las personas con alguno de los roles marcados ven la transición.',
      },
      is_assignee: {
        label: 'Quien ejecuta es el responsable',
        description: 'Solo la persona asignada a la incidencia puede ejecutarla.',
      },
      is_reporter: {
        label: 'Quien ejecuta reportó la incidencia',
        description: 'Solo quien reportó la incidencia puede ejecutarla.',
      },
      permission: {
        label: 'Quien ejecuta tiene un permiso',
        description: 'Exige un permiso del proyecto.',
      },
      field_equals: {
        label: 'Un campo tiene un valor',
        description: 'La transición solo está disponible si el campo vale lo indicado.',
      },
      required_field: {
        label: 'Un campo es obligatorio',
        description: 'Pide un valor para el campo antes de cambiar de estado.',
      },
      comment_required: {
        label: 'Exigir un comentario',
        description: 'Quien ejecuta debe escribir un comentario.',
      },
      resolution_required: {
        label: 'Exigir una resolución',
        description: 'Quien ejecuta debe elegir una resolución.',
      },
      subtasks_done: {
        label: 'Subtareas completadas',
        description: 'Todas las subtareas deben estar en un estado de categoría Hecho.',
      },
      assignee_set: {
        label: 'Exigir un responsable',
        description: 'La incidencia debe tener responsable o se pedirá uno.',
      },
      set_resolution: {
        label: 'Establecer la resolución',
        description: 'Fija la resolución de la incidencia al ejecutar la transición.',
      },
      clear_resolution: {
        label: 'Borrar la resolución',
        description: 'Quita la resolución, por ejemplo al reabrir.',
      },
      assign: {
        label: 'Asignar la incidencia',
        description: 'Cambia el responsable al ejecutar la transición.',
      },
      set_field: {
        label: 'Fijar el valor de un campo',
        description: 'Escribe un valor fijo en un campo.',
      },
      add_comment: {
        label: 'Añadir un comentario',
        description: 'Deja un comentario automático en la incidencia.',
      },
      emit: {
        label: 'Emitir un evento',
        description: 'Publica un evento con nombre para las automatizaciones.',
      },
    },
    params: {
      roles: { label: 'Roles permitidos' },
      permission: { label: 'Permiso' },
      field: {
        label: 'Campo',
        help: 'Un campo estándar o un campo personalizado (cf_…).',
      },
      value: { label: 'Valor' },
      resolution: { label: 'Resolución' },
      to: { label: 'Asignar a' },
      text: {
        label: 'Texto del comentario',
        help: 'Máximo 2000 caracteres.',
      },
      event: {
        label: 'Nombre del evento',
        help: 'Minúsculas, números y guiones bajos separados por puntos.',
      },
    },
    customField: 'Campo personalizado',
    unknownRuleType: 'Tipo de regla desconocido.',
    chooseRole: 'Elige al menos un rol.',
    indicate: (label) => `Indica «${label}».`,
  },
  {
    projectRoles: [
      { value: 'lead', label: 'Lead' },
      { value: 'contributor', label: 'Contributor' },
      { value: 'viewer', label: 'Viewer' },
    ],
    assignTargets: [
      { value: 'reporter', label: 'Whoever reported the issue' },
      { value: 'current_user', label: 'Whoever runs the transition' },
      { value: 'lead', label: 'The project lead' },
      { value: 'unassigned', label: 'Nobody (unassigned)' },
    ],
    permissions: [
      { value: 'edit_issue', label: 'Edit issues' },
      { value: 'assign_issue', label: 'Assign issues' },
      { value: 'transition_issue', label: 'Change status' },
      { value: 'comment_issue', label: 'Comment' },
      { value: 'move_cards', label: 'Move cards' },
      { value: 'manage_sprints', label: 'Manage sprints' },
      { value: 'manage_workflow', label: 'Manage the workflow' },
      { value: 'manage_members', label: 'Manage members' },
      { value: 'edit_project', label: 'Edit the project' },
    ],
    standardFields: [
      { value: 'story_points', label: 'Story points' },
      { value: 'due_date', label: 'Due date' },
      { value: 'start_date', label: 'Start date' },
      { value: 'flagged', label: 'Flagged' },
    ],
    rules: {
      user_in_role: {
        label: 'The person running it has a role',
        description: 'Only people with one of the marked roles see the transition.',
      },
      is_assignee: {
        label: 'The person running it is the assignee',
        description: 'Only the person assigned to the issue can run it.',
      },
      is_reporter: {
        label: 'The person running it reported the issue',
        description: 'Only whoever reported the issue can run it.',
      },
      permission: {
        label: 'The person running it has a permission',
        description: 'Requires a project permission.',
      },
      field_equals: {
        label: 'A field has a value',
        description: 'The transition is only available if the field has the given value.',
      },
      required_field: {
        label: 'A field is required',
        description: 'Asks for a value for the field before changing status.',
      },
      comment_required: {
        label: 'Require a comment',
        description: 'The person running it must write a comment.',
      },
      resolution_required: {
        label: 'Require a resolution',
        description: 'The person running it must choose a resolution.',
      },
      subtasks_done: {
        label: 'Subtasks completed',
        description: 'All subtasks must be in a status of the Done category.',
      },
      assignee_set: {
        label: 'Require an assignee',
        description: 'The issue must have an assignee or one will be requested.',
      },
      set_resolution: {
        label: 'Set the resolution',
        description: 'Sets the issue resolution when the transition runs.',
      },
      clear_resolution: {
        label: 'Clear the resolution',
        description: 'Removes the resolution, for example when reopening.',
      },
      assign: {
        label: 'Assign the issue',
        description: 'Changes the assignee when the transition runs.',
      },
      set_field: {
        label: 'Set the value of a field',
        description: 'Writes a fixed value to a field.',
      },
      add_comment: {
        label: 'Add a comment',
        description: 'Leaves an automatic comment on the issue.',
      },
      emit: {
        label: 'Emit an event',
        description: 'Publishes a named event for the automations.',
      },
    },
    params: {
      roles: { label: 'Allowed roles' },
      permission: { label: 'Permission' },
      field: {
        label: 'Field',
        help: 'A standard field or a custom field (cf_…).',
      },
      value: { label: 'Value' },
      resolution: { label: 'Resolution' },
      to: { label: 'Assign to' },
      text: {
        label: 'Comment text',
        help: 'Maximum 2000 characters.',
      },
      event: {
        label: 'Event name',
        help: 'Lowercase letters, numbers and underscores separated by dots.',
      },
    },
    customField: 'Custom field',
    unknownRuleType: 'Unknown rule type.',
    chooseRole: 'Choose at least one role.',
    indicate: (label) => `Enter "${label}".`,
  },
);

export const PROJECT_ROLE_OPTIONS: readonly RuleOption[] = RULE_MESSAGES.es.projectRoles;

export const ASSIGN_TARGET_OPTIONS: readonly RuleOption[] = RULE_MESSAGES.es.assignTargets;

export const PERMISSION_OPTIONS: readonly RuleOption[] = RULE_MESSAGES.es.permissions;

/** Value of the "done" resolution that the server maps to the organization default. */
export const DEFAULT_DONE_RESOLUTION = 'done';

/** Standard fields a transition may ask for, besides the custom ones (`cf_` plus 32 hex digits). */
export const STANDARD_FIELD_OPTIONS: readonly RuleOption[] = RULE_MESSAGES.es.standardFields;

function paramSpec(
  texts: RuleTexts,
  key: string,
  control: RuleParamControl,
  placeholder?: string,
): RuleParamSpec {
  const text = texts.params[key];
  return {
    key,
    label: text.label,
    control,
    ...(text.help ? { help: text.help } : {}),
    ...(placeholder ? { placeholder } : {}),
  };
}

/** Typed registry of every rule the engine understands, in the given texts. */
export function buildRuleSpecs(texts: RuleTexts): readonly RuleSpec[] {
  const spec = (type: string, kind: RuleKind, params: readonly RuleParamSpec[]): RuleSpec => ({
    type,
    kind,
    label: texts.rules[type].label,
    description: texts.rules[type].description,
    params,
  });
  const field = paramSpec(texts, 'field', 'field');
  return [
    spec('user_in_role', 'condition', [paramSpec(texts, 'roles', 'roles')]),
    spec('is_assignee', 'condition', []),
    spec('is_reporter', 'condition', []),
    spec('permission', 'condition', [paramSpec(texts, 'permission', 'permission')]),
    spec('field_equals', 'condition', [field, paramSpec(texts, 'value', 'text')]),
    spec('required_field', 'validator', [field]),
    spec('comment_required', 'validator', []),
    spec('resolution_required', 'validator', []),
    spec('subtasks_done', 'validator', []),
    spec('assignee_set', 'validator', []),
    spec('set_resolution', 'postFunction', [paramSpec(texts, 'resolution', 'resolution')]),
    spec('clear_resolution', 'postFunction', []),
    spec('assign', 'postFunction', [paramSpec(texts, 'to', 'assignTarget')]),
    spec('set_field', 'postFunction', [field, paramSpec(texts, 'value', 'text')]),
    spec('add_comment', 'postFunction', [paramSpec(texts, 'text', 'textarea')]),
    spec('emit', 'postFunction', [paramSpec(texts, 'event', 'text', 'issue.reviewed')]),
  ];
}

/** Spanish registry of the rules. */
export const RULE_SPECS: readonly RuleSpec[] = buildRuleSpecs(RULE_MESSAGES.es);

export function specsOfKind(
  kind: RuleKind,
  specs: readonly RuleSpec[] = RULE_SPECS,
): readonly RuleSpec[] {
  return specs.filter((spec) => spec.kind === kind);
}

export function ruleSpec(
  type: string,
  specs: readonly RuleSpec[] = RULE_SPECS,
): RuleSpec | undefined {
  return specs.find((spec) => spec.type === type);
}

/** New rule of a type with the default value of every parameter. */
export function newRule(type: string): WorkflowRule {
  const spec = ruleSpec(type);
  const params: Record<string, unknown> = {};
  for (const param of spec?.params ?? []) {
    if (param.control === 'roles') params[param.key] = ['lead'];
    else if (param.control === 'permission') params[param.key] = 'edit_issue';
    else if (param.control === 'assignTarget') params[param.key] = 'current_user';
    else if (param.control === 'resolution') params[param.key] = DEFAULT_DONE_RESOLUTION;
    else params[param.key] = '';
  }
  return { type, params };
}

/** Name of a field for display: standard fields by name, custom ones as "Campo personalizado". */
export function fieldLabel(field: string, texts: RuleTexts = RULE_MESSAGES.es): string {
  const standard = texts.standardFields.find((option) => option.value === field);
  if (standard) return standard.label;
  return field.startsWith('cf_') ? texts.customField : field;
}

function optionLabel(options: readonly RuleOption[], value: unknown): string {
  return options.find((option) => option.value === value)?.label ?? String(value ?? '');
}

/** One-line description of a rule with its parameters, for tables and chips. */
export function describeRule(rule: WorkflowRule, texts: RuleTexts = RULE_MESSAGES.es): string {
  const label = texts.rules[rule.type]?.label ?? rule.type;
  const params = rule.params;
  switch (rule.type) {
    case 'user_in_role': {
      const roles = Array.isArray(params['roles']) ? (params['roles'] as string[]) : [];
      const names = roles.map((role) => optionLabel(texts.projectRoles, role));
      return `${label}: ${names.join(', ')}`;
    }
    case 'permission':
      return `${label}: ${optionLabel(texts.permissions, params['permission'])}`;
    case 'field_equals':
    case 'set_field': {
      const field = fieldLabel(String(params['field'] ?? ''), texts);
      return `${label}: ${field} = ${String(params['value'] ?? '')}`;
    }
    case 'required_field':
      return `${label}: ${fieldLabel(String(params['field'] ?? ''), texts)}`;
    case 'assign':
      return `${label}: ${optionLabel(texts.assignTargets, params['to'])}`;
    case 'emit':
      return `${label}: ${String(params['event'] ?? '')}`;
    default:
      return label;
  }
}

/**
 * Client-side check of a rule form: a message for the first missing parameter, or null.
 * Spanish by default.
 */
export function ruleFieldError(
  rule: WorkflowRule,
  texts: RuleTexts = RULE_MESSAGES.es,
): string | null {
  const spec = ruleSpec(rule.type, buildRuleSpecs(texts));
  if (!spec) return texts.unknownRuleType;
  for (const param of spec.params) {
    const value = rule.params[param.key];
    if (param.control === 'roles') {
      if (!Array.isArray(value) || value.length === 0) return texts.chooseRole;
    } else if (typeof value !== 'string' || value.trim() === '') {
      if (param.control !== 'text' || spec.type !== 'field_equals') {
        return texts.indicate(param.label.toLowerCase());
      }
    }
  }
  return null;
}
