import { Routes } from '@angular/router';
import { injectMessages } from '@corelog/core';

import { AUTOMATION_ROUTE_MESSAGES } from './automation.messages';

/**
 * Automation section of the project settings: the rules list and the builder (new and existing rule). Mounted
 * by the settings area under `automation`.
 */
export const AUTOMATION_ROUTES: Routes = [
  {
    path: '',
    title: () => injectMessages(AUTOMATION_ROUTE_MESSAGES)().list,
    loadComponent: () =>
      import('./automation-rules-page/automation-rules-page').then((m) => m.AutomationRulesPage),
  },
  {
    path: 'new',
    title: () => injectMessages(AUTOMATION_ROUTE_MESSAGES)().newRule,
    loadComponent: () =>
      import('./rule-editor-page/rule-editor-page').then((m) => m.RuleEditorPage),
  },
  {
    path: ':ruleId',
    title: () => injectMessages(AUTOMATION_ROUTE_MESSAGES)().editRule,
    loadComponent: () =>
      import('./rule-editor-page/rule-editor-page').then((m) => m.RuleEditorPage),
  },
];
