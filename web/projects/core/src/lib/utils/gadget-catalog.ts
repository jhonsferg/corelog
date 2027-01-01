import { defineMessages } from '../i18n/language.service';
import type { GadgetConfig, GadgetType } from '../models/dashboard-v2.model';

/** Kind of input a configuration field needs. */
export type GadgetFieldKind =
  'number' | 'boolean' | 'select' | 'text' | 'textarea' | 'project' | 'filter' | 'multi';

export interface GadgetFieldOption {
  readonly value: string;
  readonly label: string;
}

export interface GadgetField {
  readonly key: string;
  readonly label: string;
  readonly kind: GadgetFieldKind;
  readonly help?: string;
  readonly min?: number;
  readonly max?: number;
  readonly options?: readonly GadgetFieldOption[];
  /** Placeholder or empty option text of selects. */
  readonly placeholder?: string;
}

export type GadgetCategory = 'issues' | 'charts' | 'activity' | 'other';

export interface GadgetDefinition {
  readonly type: GadgetType;
  readonly label: string;
  readonly description: string;
  readonly category: GadgetCategory;
  /** PrimeIcons class. */
  readonly icon: string;
  readonly defaultConfig: GadgetConfig;
  readonly fields: readonly GadgetField[];
}

/** Every text of the gadget catalog. Spanish gives the shape. */
export interface GadgetFieldText {
  readonly label: string;
  readonly help?: string;
  readonly placeholder?: string;
}

export interface GadgetCatalogTexts {
  readonly categories: Readonly<Record<GadgetCategory, string>>;
  readonly statFields: readonly GadgetFieldOption[];
  readonly issueColumns: readonly GadgetFieldOption[];
  readonly favoriteTypes: readonly GadgetFieldOption[];
  /** Keyed by field name: the same label can be shared by several gadgets. */
  readonly fields: Readonly<Record<string, GadgetFieldText>>;
  /** Keyed by gadget type. */
  readonly gadgets: Readonly<
    Record<string, { readonly label: string; readonly description: string }>
  >;
}

export const GADGET_CATALOG_MESSAGES = defineMessages<GadgetCatalogTexts>(
  {
    categories: {
      issues: 'Incidencias',
      charts: 'Gráficos y estadísticas',
      activity: 'Actividad y calendario',
      other: 'Otros',
    },
    statFields: [
      { value: 'status', label: 'Estado' },
      { value: 'assignee', label: 'Responsable' },
      { value: 'priority', label: 'Prioridad' },
      { value: 'type', label: 'Tipo' },
      { value: 'label', label: 'Etiqueta' },
      { value: 'project', label: 'Proyecto' },
    ],
    issueColumns: [
      { value: 'key', label: 'Clave' },
      { value: 'summary', label: 'Resumen' },
      { value: 'status', label: 'Estado' },
      { value: 'priority', label: 'Prioridad' },
      { value: 'type', label: 'Tipo' },
      { value: 'assignee', label: 'Responsable' },
      { value: 'due', label: 'Vencimiento' },
      { value: 'updated', label: 'Actualizada' },
    ],
    favoriteTypes: [
      { value: 'project', label: 'Proyectos' },
      { value: 'filter', label: 'Filtros' },
      { value: 'board', label: 'Tableros' },
      { value: 'dashboard', label: 'Paneles' },
      { value: 'issue', label: 'Incidencias' },
    ],
    fields: {
      rows: { label: 'Filas', help: 'Entre 1 y 50.' },
      groups: { label: 'Grupos', help: 'Entre 1 y 20.' },
      project: { label: 'Proyecto', placeholder: 'Todos mis proyectos' },
      includeDone: { label: 'Incluir incidencias terminadas' },
      savedFilter: { label: 'Filtro guardado', placeholder: 'Usar una consulta' },
      query: {
        label: 'Consulta CoreQL',
        help: 'Se usa solo cuando no eliges un filtro guardado.',
      },
      columns: { label: 'Columnas' },
      groupBy: { label: 'Agrupar por' },
      rowsAxis: { label: 'Filas' },
      columnsAxis: { label: 'Columnas' },
      days: { label: 'Días', help: 'Entre 7 y 90.' },
      daysAhead: { label: 'Días por delante', help: 'Entre 1 y 60.' },
      types: { label: 'Tipos', help: 'Sin marcar, se muestran todos.' },
      markdown: { label: 'Contenido (Markdown)', help: 'Hasta 10000 caracteres.' },
    },
    gadgets: {
      assigned_to_me: {
        label: 'Asignadas a mí',
        description: 'Tus incidencias abiertas, de la más reciente a la más antigua.',
      },
      created_by_me: {
        label: 'Creadas por mí',
        description: 'Las incidencias que has creado.',
      },
      filter_results: {
        label: 'Resultados de un filtro',
        description: 'Incidencias de un filtro guardado o de una consulta CoreQL.',
      },
      issue_statistics: {
        label: 'Estadísticas de incidencias',
        description: 'Cuántas incidencias hay por estado, responsable, prioridad u otro campo.',
      },
      pie: {
        label: 'Gráfico circular',
        description: 'El reparto de incidencias por un campo, como un gráfico circular.',
      },
      two_dimensional: {
        label: 'Estadísticas en dos dimensiones',
        description: 'Una tabla que cruza dos campos, por ejemplo estado y responsable.',
      },
      created_vs_resolved: {
        label: 'Creadas frente a resueltas',
        description: 'Cuántas incidencias se crean y se resuelven cada día.',
      },
      sprint_burndown: {
        label: 'Burndown del sprint',
        description: 'Trabajo pendiente del sprint activo frente a la línea ideal.',
      },
      activity_stream: {
        label: 'Actividad reciente',
        description: 'Los últimos cambios en las incidencias de tus proyectos.',
      },
      calendar_upcoming: {
        label: 'Próximos eventos',
        description: 'Eventos del calendario, fechas de sprints y vencimientos próximos.',
      },
      recent_projects: {
        label: 'Proyectos recientes',
        description: 'Los proyectos que has abierto hace poco.',
      },
      favorites: {
        label: 'Favoritos',
        description: 'Proyectos, filtros, tableros y paneles que has marcado con una estrella.',
      },
      text: {
        label: 'Texto',
        description: 'Una nota en Markdown: instrucciones, enlaces o avisos para el equipo.',
      },
    },
  },
  {
    categories: {
      issues: 'Issues',
      charts: 'Charts and statistics',
      activity: 'Activity and calendar',
      other: 'Other',
    },
    statFields: [
      { value: 'status', label: 'Status' },
      { value: 'assignee', label: 'Assignee' },
      { value: 'priority', label: 'Priority' },
      { value: 'type', label: 'Type' },
      { value: 'label', label: 'Label' },
      { value: 'project', label: 'Project' },
    ],
    issueColumns: [
      { value: 'key', label: 'Key' },
      { value: 'summary', label: 'Summary' },
      { value: 'status', label: 'Status' },
      { value: 'priority', label: 'Priority' },
      { value: 'type', label: 'Type' },
      { value: 'assignee', label: 'Assignee' },
      { value: 'due', label: 'Due date' },
      { value: 'updated', label: 'Updated' },
    ],
    favoriteTypes: [
      { value: 'project', label: 'Projects' },
      { value: 'filter', label: 'Filters' },
      { value: 'board', label: 'Boards' },
      { value: 'dashboard', label: 'Dashboards' },
      { value: 'issue', label: 'Issues' },
    ],
    fields: {
      rows: { label: 'Rows', help: 'Between 1 and 50.' },
      groups: { label: 'Groups', help: 'Between 1 and 20.' },
      project: { label: 'Project', placeholder: 'All my projects' },
      includeDone: { label: 'Include finished issues' },
      savedFilter: { label: 'Saved filter', placeholder: 'Use a query' },
      query: {
        label: 'CoreQL query',
        help: 'Used only when you do not choose a saved filter.',
      },
      columns: { label: 'Columns' },
      groupBy: { label: 'Group by' },
      rowsAxis: { label: 'Rows' },
      columnsAxis: { label: 'Columns' },
      days: { label: 'Days', help: 'Between 7 and 90.' },
      daysAhead: { label: 'Days ahead', help: 'Between 1 and 60.' },
      types: { label: 'Types', help: 'If none is checked, all are shown.' },
      markdown: { label: 'Content (Markdown)', help: 'Up to 10000 characters.' },
    },
    gadgets: {
      assigned_to_me: {
        label: 'Assigned to me',
        description: 'Your open issues, from the newest to the oldest.',
      },
      created_by_me: {
        label: 'Created by me',
        description: 'The issues you have created.',
      },
      filter_results: {
        label: 'Filter results',
        description: 'Issues from a saved filter or a CoreQL query.',
      },
      issue_statistics: {
        label: 'Issue statistics',
        description: 'How many issues there are per status, assignee, priority or other field.',
      },
      pie: {
        label: 'Pie chart',
        description: 'The split of issues by a field, as a pie chart.',
      },
      two_dimensional: {
        label: 'Two-dimensional statistics',
        description: 'A table that crosses two fields, for example status and assignee.',
      },
      created_vs_resolved: {
        label: 'Created versus resolved',
        description: 'How many issues are created and resolved each day.',
      },
      sprint_burndown: {
        label: 'Sprint burndown',
        description: 'Work left in the active sprint against the ideal line.',
      },
      activity_stream: {
        label: 'Recent activity',
        description: 'The latest changes to the issues in your projects.',
      },
      calendar_upcoming: {
        label: 'Upcoming events',
        description: 'Calendar events, sprint dates and upcoming due dates.',
      },
      recent_projects: {
        label: 'Recent projects',
        description: 'The projects you opened recently.',
      },
      favorites: {
        label: 'Favorites',
        description: 'Projects, filters, boards and dashboards you starred.',
      },
      text: {
        label: 'Text',
        description: 'A Markdown note: instructions, links or notices for the team.',
      },
    },
  },
);

/** Builds the catalog in the given texts. Spanish by default. */
export function gadgetCatalogIn(
  texts: GadgetCatalogTexts = GADGET_CATALOG_MESSAGES.es,
): readonly GadgetDefinition[] {
  const field = (
    textKey: string,
    spec: Omit<GadgetField, 'label' | 'help' | 'placeholder'>,
  ): GadgetField => {
    const text = texts.fields[textKey];
    return {
      ...spec,
      label: text.label,
      ...(text.help ? { help: text.help } : {}),
      ...(text.placeholder ? { placeholder: text.placeholder } : {}),
    };
  };
  const rows = field('rows', { key: 'limit', kind: 'number', min: 1, max: 50 });
  const groups = field('groups', { key: 'limit', kind: 'number', min: 1, max: 20 });
  const project = field('project', { key: 'project_id', kind: 'project' });
  const includeDone = field('includeDone', { key: 'include_done', kind: 'boolean' });
  const gadget = (
    type: GadgetType,
    spec: Omit<GadgetDefinition, 'type' | 'label' | 'description'>,
  ): GadgetDefinition => ({
    type,
    label: texts.gadgets[type].label,
    description: texts.gadgets[type].description,
    ...spec,
  });
  const statFields = texts.statFields;
  return [
    gadget('assigned_to_me', {
      category: 'issues',
      icon: 'pi-user',
      defaultConfig: { limit: 10, include_done: false },
      fields: [rows, includeDone],
    }),
    gadget('created_by_me', {
      category: 'issues',
      icon: 'pi-pencil',
      defaultConfig: { limit: 10, include_done: false },
      fields: [rows, includeDone],
    }),
    gadget('filter_results', {
      category: 'issues',
      icon: 'pi-filter',
      defaultConfig: { query: 'statusCategory != done ORDER BY updated DESC', limit: 10 },
      fields: [
        field('savedFilter', { key: 'filter_id', kind: 'filter' }),
        field('query', { key: 'query', kind: 'textarea' }),
        field('columns', { key: 'columns', kind: 'multi', options: texts.issueColumns }),
        rows,
      ],
    }),
    gadget('issue_statistics', {
      category: 'charts',
      icon: 'pi-chart-bar',
      defaultConfig: { group_by: 'status', include_done: true, limit: 10 },
      fields: [
        field('groupBy', { key: 'group_by', kind: 'select', options: statFields }),
        project,
        includeDone,
        groups,
      ],
    }),
    gadget('pie', {
      category: 'charts',
      icon: 'pi-chart-pie',
      defaultConfig: { group_by: 'status', include_done: true, limit: 10 },
      fields: [
        field('groupBy', { key: 'group_by', kind: 'select', options: statFields }),
        project,
        includeDone,
        groups,
      ],
    }),
    gadget('two_dimensional', {
      category: 'charts',
      icon: 'pi-table',
      defaultConfig: { x_axis: 'status', y_axis: 'assignee', include_done: true, limit: 10 },
      fields: [
        field('columnsAxis', { key: 'x_axis', kind: 'select', options: statFields }),
        field('rowsAxis', { key: 'y_axis', kind: 'select', options: statFields }),
        project,
        includeDone,
        groups,
      ],
    }),
    gadget('created_vs_resolved', {
      category: 'charts',
      icon: 'pi-chart-line',
      defaultConfig: { days: 30 },
      fields: [project, field('days', { key: 'days', kind: 'number', min: 7, max: 90 })],
    }),
    gadget('sprint_burndown', {
      category: 'charts',
      icon: 'pi-arrow-down-right',
      defaultConfig: {},
      fields: [project],
    }),
    gadget('activity_stream', {
      category: 'activity',
      icon: 'pi-history',
      defaultConfig: { limit: 10 },
      fields: [project, rows],
    }),
    gadget('calendar_upcoming', {
      category: 'activity',
      icon: 'pi-calendar',
      defaultConfig: { days: 14, limit: 10 },
      fields: [
        field('daysAhead', { key: 'days', kind: 'number', min: 1, max: 60 }),
        rows,
      ],
    }),
    gadget('recent_projects', {
      category: 'other',
      icon: 'pi-folder-open',
      defaultConfig: { limit: 10 },
      fields: [rows],
    }),
    gadget('favorites', {
      category: 'other',
      icon: 'pi-star',
      defaultConfig: { types: [], limit: 10 },
      fields: [
        field('types', { key: 'types', kind: 'multi', options: texts.favoriteTypes }),
        rows,
      ],
    }),
    gadget('text', {
      category: 'other',
      icon: 'pi-align-left',
      defaultConfig: { markdown: '' },
      fields: [field('markdown', { key: 'markdown', kind: 'textarea' })],
    }),
  ];
}

/** Gadgets a dashboard can hold, in the order of the catalog. Spanish. */
export const GADGET_CATALOG: readonly GadgetDefinition[] = gadgetCatalogIn();

export const GADGET_CATEGORY_LABELS: Readonly<Record<GadgetCategory, string>> =
  GADGET_CATALOG_MESSAGES.es.categories;

export const STAT_FIELD_OPTIONS: readonly GadgetFieldOption[] =
  GADGET_CATALOG_MESSAGES.es.statFields;

export const ISSUE_COLUMN_OPTIONS: readonly GadgetFieldOption[] =
  GADGET_CATALOG_MESSAGES.es.issueColumns;

export const FAVORITE_TYPE_OPTIONS: readonly GadgetFieldOption[] =
  GADGET_CATALOG_MESSAGES.es.favoriteTypes;

const BY_TYPE = new Map<GadgetType, GadgetDefinition>(GADGET_CATALOG.map((d) => [d.type, d]));

/** Definition of a gadget type in the given catalog (Spanish by default). */
export function gadgetDefinition(
  type: GadgetType,
  catalog: readonly GadgetDefinition[] = GADGET_CATALOG,
): GadgetDefinition {
  const found =
    catalog === GADGET_CATALOG ? BY_TYPE.get(type) : catalog.find((d) => d.type === type);
  if (!found) throw new Error(`Unknown gadget type: ${type}`);
  return found;
}

/**
 * Configuration to send: nulls and empty strings are dropped for optional ids, and for a filter gadget
 * a saved filter wins over the query (the API accepts only one of them).
 */
export function cleanGadgetConfig(type: GadgetType, config: GadgetConfig): GadgetConfig {
  const cleaned: Record<string, unknown> = {};
  for (const [key, value] of Object.entries(config)) {
    if (value === null || value === undefined) continue;
    if (typeof value === 'string' && value.trim() === '' && key !== 'markdown') continue;
    if (key === 'columns' && Array.isArray(value) && value.length === 0) continue;
    cleaned[key] = typeof value === 'string' && key === 'query' ? value.trim() : value;
  }
  if (type === 'filter_results' && cleaned['filter_id']) delete cleaned['query'];
  return cleaned;
}
