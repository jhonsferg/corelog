import { defineMessages } from '@corelog/core';

export const ISSUE_STATUS_DIALOG_MESSAGES = defineMessages(
  {
    heading: 'Cambiar estado',
    headingBulk: (count: number) => `Cambiar el estado de ${count} incidencias`,
    loadingTransitions: 'Cargando las transiciones disponibles…',
    sameStatusHint: 'Todas están en el mismo estado: se ejecuta la misma transición en cada una.',
    differentStatusHint:
      'Están en estados distintos: cada una pasa al estado elegido si su flujo lo permite.',
    noTransitions: 'No hay transiciones disponibles desde este estado.',
    newStatusGroup: 'Nuevo estado',
    needsData: 'Pide datos: puede fallar',
    resultSummary: (changed: number, failed: number) =>
      `${changed} cambiadas, ${failed} con error.`,
    close: 'Cerrar',
    cancel: 'Cancelar',
    changeStatus: 'Cambiar estado',
    changedOne: 'Se cambió el estado de 1 incidencia',
    changedMany: (count: number) => `Se cambió el estado de ${count} incidencias`,
  },
  {
    heading: 'Change status',
    headingBulk: (count: number) => `Change the status of ${count} issues`,
    loadingTransitions: 'Loading the available transitions…',
    sameStatusHint: 'They are all in the same status: the same transition runs on each one.',
    differentStatusHint:
      'They are in different statuses: each one moves to the chosen status if its workflow allows it.',
    noTransitions: 'No transitions are available from this status.',
    newStatusGroup: 'New status',
    needsData: 'Asks for data: may fail',
    resultSummary: (changed: number, failed: number) =>
      `${changed} changed, ${failed} with errors.`,
    close: 'Close',
    cancel: 'Cancel',
    changeStatus: 'Change status',
    changedOne: 'The status of 1 issue was changed',
    changedMany: (count: number) => `The status of ${count} issues was changed`,
  },
);
