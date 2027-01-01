import { defineMessages } from '@corelog/core';

export const ERROR_PAGE_MESSAGES = defineMessages(
  {
    home: 'Volver al inicio',
    retry: 'Reintentar',
    copy: {
      403: {
        title: 'No tienes acceso a esta página',
        description:
          'Tu cuenta no tiene permiso para ver este contenido. Pide acceso a un administrador de la organización.',
      },
      404: {
        title: 'No encontramos esta página',
        description: 'La dirección no existe o el contenido se ha movido o eliminado.',
      },
      500: {
        title: 'Algo salió mal',
        description: 'No se pudo cargar esta página. Inténtalo de nuevo o vuelve al inicio.',
      },
    },
  },
  {
    home: 'Back to home',
    retry: 'Retry',
    copy: {
      403: {
        title: 'You do not have access to this page',
        description:
          'Your account is not allowed to view this content. Ask an organization administrator for access.',
      },
      404: {
        title: 'We could not find this page',
        description: 'The address does not exist, or the content has moved or been deleted.',
      },
      500: {
        title: 'Something went wrong',
        description: 'This page could not be loaded. Try again or go back to the home page.',
      },
    },
  },
);
