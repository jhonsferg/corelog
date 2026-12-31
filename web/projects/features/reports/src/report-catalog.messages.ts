import { defineMessages } from '@corelog/core';

/** Names and descriptions of the reports of the catalog, and the titles of the hub groups. */
export const REPORT_CATALOG_MESSAGES = defineMessages(
  {
    kinds: {
      burndown: {
        title: 'Burndown del sprint',
        description: 'Trabajo restante día a día frente a la línea ideal.',
      },
      burnup: {
        title: 'Burnup del sprint',
        description: 'Alcance total y trabajo completado día a día.',
      },
      velocity: {
        title: 'Velocidad',
        description: 'Puntos comprometidos y completados en los últimos sprints.',
      },
      'cumulative-flow': {
        title: 'Flujo acumulado',
        description: 'Incidencias por categoría de estado y día.',
      },
      'sprint-report': {
        title: 'Resumen del sprint',
        description: 'Comprometido, completado, añadido y retirado de un sprint.',
      },
      control: {
        title: 'Gráfico de control',
        description: 'Tiempo de ciclo de las incidencias resueltas.',
      },
      'created-vs-resolved': {
        title: 'Creadas frente a resueltas',
        description: 'Incidencias creadas y resueltas por día, semana o mes.',
      },
      'resolution-time': {
        title: 'Tiempo de resolución',
        description: 'Promedio, mediana y percentil 90 hasta resolver.',
      },
      'time-tracking': {
        title: 'Seguimiento de tiempo',
        description: 'Tiempo estimado frente a dedicado.',
      },
      workload: {
        title: 'Carga de trabajo',
        description: 'Incidencias abiertas y estimación restante por persona.',
      },
      version: {
        title: 'Versión',
        description: 'Progreso y detalle de las incidencias de una versión.',
      },
    },
    groups: {
      agile: 'Ágil',
      flow: 'Tiempo y flujo',
      versions: 'Versiones',
    },
  },
  {
    kinds: {
      burndown: {
        title: 'Sprint burndown',
        description: 'Remaining work day by day against the ideal line.',
      },
      burnup: {
        title: 'Sprint burnup',
        description: 'Total scope and completed work day by day.',
      },
      velocity: {
        title: 'Velocity',
        description: 'Points committed and completed in the last sprints.',
      },
      'cumulative-flow': {
        title: 'Cumulative flow',
        description: 'Issues by status category and day.',
      },
      'sprint-report': {
        title: 'Sprint report',
        description: 'Committed, completed, added and removed work of a sprint.',
      },
      control: {
        title: 'Control chart',
        description: 'Cycle time of the resolved issues.',
      },
      'created-vs-resolved': {
        title: 'Created versus resolved',
        description: 'Issues created and resolved by day, week or month.',
      },
      'resolution-time': {
        title: 'Resolution time',
        description: 'Average, median and 90th percentile until resolution.',
      },
      'time-tracking': {
        title: 'Time tracking',
        description: 'Estimated time against time spent.',
      },
      workload: {
        title: 'Workload',
        description: 'Open issues and remaining estimate per person.',
      },
      version: {
        title: 'Version',
        description: 'Progress and detail of the issues of a version.',
      },
    },
    groups: {
      agile: 'Agile',
      flow: 'Time and flow',
      versions: 'Versions',
    },
  },
);
