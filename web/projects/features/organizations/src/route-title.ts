import { inject } from '@angular/core';
import { ResolveFn } from '@angular/router';
import { LanguageService } from '@corelog/core';

import { ROUTE_TITLE_MESSAGES, RouteTitleKey } from './route-titles.messages';

/**
 * Title of a route in the language of the interface. The title is read when the route is entered, so
 * a language change applies from the next navigation.
 */
export function routeTitle(key: RouteTitleKey): ResolveFn<string> {
  return () => ROUTE_TITLE_MESSAGES[inject(LanguageService).language()][key];
}
