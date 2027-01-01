import { defineMessages } from '@corelog/core';

export const NOTES_PAGE_MESSAGES = defineMessages(
  {
    title: 'Mis apuntes',
    subtitle: 'Tus notas personales. Solo tú puedes ver tus notas.',
    navLabel: 'Filtrar notas',
    all: 'Todas',
    pinned: 'Fijadas',
    tagsTitle: 'Etiquetas',
    searchLabel: 'Buscar en mis notas',
    loadingLabel: 'Cargando notas',
    loadFailed: 'No se pudieron cargar tus notas.',
    examplesTitle: 'Ejemplos',
    emptyTitle: 'Aún no tienes notas',
    emptyDescription:
      'Escribe ideas, pendientes o enlaces. Solo tú puedes verlos. ' +
      'Empieza con uno de estos ejemplos o crea el tuyo.',
    createFirst: 'Crear mi primera nota',
    useExample: 'Usar este ejemplo',
    noMatchTitle: 'Ninguna nota coincide',
    noMatchDescription: 'Prueba con otra búsqueda o quita los filtros.',
    clearFilters: 'Quitar filtros',
    others: 'Otras',
    loadMore: 'Cargar más',
    undoLabel: 'Nota eliminada',
    undo: 'Deshacer',
    examples: [
      {
        title: 'Ideas para la próxima reunión',
        body: '- Revisar las incidencias abiertas\n- Preparar la demo\n- Pedir feedback',
        tag: 'reuniones',
      },
      {
        title: 'Pendientes de la semana',
        body: '- Responder a soporte\n- Actualizar el tablero\n- Cerrar el sprint',
        tag: 'pendientes',
      },
      {
        title: 'Enlaces útiles',
        body: 'Guarda aquí **enlaces**, comandos o fragmentos que no quieres perder.',
        tag: 'recursos',
      },
    ],
  },
  {
    title: 'My notes',
    subtitle: 'Your personal notes. Only you can see your notes.',
    navLabel: 'Filter notes',
    all: 'All',
    pinned: 'Pinned',
    tagsTitle: 'Tags',
    searchLabel: 'Search my notes',
    loadingLabel: 'Loading notes',
    loadFailed: 'Your notes could not be loaded.',
    examplesTitle: 'Examples',
    emptyTitle: "You don't have notes yet",
    emptyDescription:
      'Write ideas, to-dos or links. Only you can see them. ' +
      'Start with one of these examples or create your own.',
    createFirst: 'Create my first note',
    useExample: 'Use this example',
    noMatchTitle: 'No note matches',
    noMatchDescription: 'Try another search or clear the filters.',
    clearFilters: 'Clear filters',
    others: 'Others',
    loadMore: 'Load more',
    undoLabel: 'Note deleted',
    undo: 'Undo',
    examples: [
      {
        title: 'Ideas for the next meeting',
        body: '- Review the open issues\n- Prepare the demo\n- Ask for feedback',
        tag: 'meetings',
      },
      {
        title: 'To-dos for the week',
        body: '- Reply to support\n- Update the board\n- Close the sprint',
        tag: 'to-dos',
      },
      {
        title: 'Useful links',
        body: 'Keep **links**, commands or snippets here that you do not want to lose.',
        tag: 'resources',
      },
    ],
  },
);
