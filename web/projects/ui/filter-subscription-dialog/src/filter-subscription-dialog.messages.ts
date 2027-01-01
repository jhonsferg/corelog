import { defineMessages } from '@corelog/core';

export const FILTER_SUBSCRIPTION_MESSAGES = defineMessages(
  {
    heading: 'Suscripción al filtro',
    frequency: 'Frecuencia',
    daily: 'Cada día',
    weekly: 'Cada semana',
    weekday: 'Día de la semana',
    /** Indexed by day of the week, Sunday first (0). */
    weekdays: ['Domingo', 'Lunes', 'Martes', 'Miércoles', 'Jueves', 'Viernes', 'Sábado'],
    hour: 'Hora',
    timezone: 'Zona horaria',
    cancelSubscription: 'Cancelar suscripción',
    close: 'Cerrar',
    save: 'Guardar',
    saved: 'Suscripción guardada',
    cancelled: 'Suscripción cancelada',
  },
  {
    heading: 'Filter subscription',
    frequency: 'Frequency',
    daily: 'Every day',
    weekly: 'Every week',
    weekday: 'Day of the week',
    weekdays: ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'],
    hour: 'Hour',
    timezone: 'Time zone',
    cancelSubscription: 'Cancel subscription',
    close: 'Close',
    save: 'Save',
    saved: 'Subscription saved',
    cancelled: 'Subscription cancelled',
  },
);
