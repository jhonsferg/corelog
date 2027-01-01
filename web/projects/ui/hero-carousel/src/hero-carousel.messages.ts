import { defineMessages } from '@corelog/core';

export const HERO_CAROUSEL_MESSAGES = defineMessages(
  {
    roleDescription: 'carrusel',
    label: 'Imágenes destacadas',
    status: (position: number, total: number, caption: string) =>
      `${position} de ${total}: ${caption}`,
    previous: 'Imagen anterior',
    next: 'Imagen siguiente',
    choose: 'Elegir imagen',
    goTo: (position: number, total: number) => `Ir a la imagen ${position} de ${total}`,
    resume: 'Reanudar la rotación',
    pause: 'Pausar la rotación',
  },
  {
    roleDescription: 'carousel',
    label: 'Featured images',
    status: (position: number, total: number, caption: string) =>
      `${position} of ${total}: ${caption}`,
    previous: 'Previous image',
    next: 'Next image',
    choose: 'Choose image',
    goTo: (position: number, total: number) => `Go to image ${position} of ${total}`,
    resume: 'Resume rotation',
    pause: 'Pause rotation',
  },
);
