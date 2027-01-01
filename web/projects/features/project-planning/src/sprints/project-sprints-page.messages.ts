import { defineMessages } from '@corelog/core';

export const PROJECT_SPRINTS_PAGE_MESSAGES = defineMessages(
  {
    loadError:
      'No se pudieron cargar los sprints. Verifica que tengas acceso al proyecto e intenta de nuevo.',
    title: 'Sprints',
    subtitle: 'Consulta los sprints del proyecto y sus informes. Se planifican desde el backlog.',
    emptyTitle: 'Aún no hay sprints',
    emptyDescription: 'Crea el primero desde el backlog y planifica su trabajo.',
    goBacklog: 'Ir al backlog',
    groups: { active: 'Sprint activo', planned: 'Planificados', closed: 'Cerrados' },
    plan: 'Planificar',
    viewBoard: 'Ver tablero',
    viewReport: 'Ver informe',
    velocity: 'Velocidad',
    velocityDescription: 'Puntos completados por los últimos sprints cerrados.',
    velocitySeries: 'Puntos completados',
    velocityHeaders: ['Sprint', 'Puntos completados'],
    closedPoints: (done: string, committed: string) => `${done} de ${committed} pts`,
    committedPoints: (points: string) => `${points} pts comprometidos`,
  },
  {
    loadError:
      'The sprints could not be loaded. Check that you have access to the project and try again.',
    title: 'Sprints',
    subtitle:
      'Review the sprints of the project and their reports. They are planned from the backlog.',
    emptyTitle: 'There are no sprints yet',
    emptyDescription: 'Create the first one from the backlog and plan its work.',
    goBacklog: 'Go to the backlog',
    groups: { active: 'Active sprint', planned: 'Planned', closed: 'Closed' },
    plan: 'Plan',
    viewBoard: 'View board',
    viewReport: 'View report',
    velocity: 'Velocity',
    velocityDescription: 'Points completed in the latest closed sprints.',
    velocitySeries: 'Points completed',
    velocityHeaders: ['Sprint', 'Points completed'],
    closedPoints: (done: string, committed: string) => `${done} of ${committed} pts`,
    committedPoints: (points: string) => `${points} pts committed`,
  },
);
