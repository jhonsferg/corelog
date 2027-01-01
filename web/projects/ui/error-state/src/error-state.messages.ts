import { defineMessages } from '@corelog/core';

export const ERROR_STATE_MESSAGES = defineMessages(
  {
    retry: 'Reintentar',
    copy: {
      network: {
        title: 'Sin conexión',
        description:
          'No pudimos comunicarnos con el servidor. Revisa tu conexión e inténtalo de nuevo.',
      },
      forbidden: {
        title: 'No tienes acceso a este contenido',
        description: 'Tu cuenta no tiene permiso para verlo. Pide acceso a un administrador.',
      },
      notFound: {
        title: 'No encontramos lo que buscas',
        description: 'Puede que se haya movido o eliminado.',
      },
      server: {
        title: 'Algo salió mal',
        description:
          'Tuvimos un problema al cargar la información. Inténtalo de nuevo en unos minutos.',
      },
      default: {
        title: 'No se pudo cargar la información',
        description: 'Inténtalo de nuevo. Si el problema continúa, avisa a un administrador.',
      },
    },
  },
  {
    retry: 'Retry',
    copy: {
      network: {
        title: 'No connection',
        description: 'We could not reach the server. Check your connection and try again.',
      },
      forbidden: {
        title: 'You do not have access to this content',
        description: 'Your account is not allowed to view it. Ask an administrator for access.',
      },
      notFound: {
        title: 'We could not find what you are looking for',
        description: 'It may have been moved or deleted.',
      },
      server: {
        title: 'Something went wrong',
        description: 'We had a problem loading the information. Try again in a few minutes.',
      },
      default: {
        title: 'The information could not be loaded',
        description: 'Try again. If the problem continues, tell an administrator.',
      },
    },
  },
);
