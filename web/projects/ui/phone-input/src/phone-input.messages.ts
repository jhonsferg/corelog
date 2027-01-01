import { defineMessages } from '@corelog/core';

export const PHONE_INPUT_MESSAGES = defineMessages(
  {
    country: (name: string, dial: string) => 'País: ' + name + ' ' + dial,
    chooseCountry: 'Elegir país',
    search: 'Buscar país o prefijo',
    countries: 'Países',
    noResults: 'Sin resultados',
  },
  {
    country: (name: string, dial: string) => 'Country: ' + name + ' ' + dial,
    chooseCountry: 'Choose country',
    search: 'Search country or dial code',
    countries: 'Countries',
    noResults: 'No results',
  },
);
