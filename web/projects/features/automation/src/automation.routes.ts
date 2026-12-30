import { Routes } from '@angular/router';

/**
 * Automation section of the project settings: the rules list and the builder (new and existing rule). Mounted
 * by the settings area under `automation`.
 */
export const AUTOMATION_ROUTES: Routes = [
  {
    path: '',
    title: 'Automation',
    loadComponent: () =>
      import('./automation-rules-page/automation-rules-page').then((m) => m.AutomationRulesPage),
  },
  {
    path: 'new',
    title: 'New rule',
    loadComponent: () =>
      import('./rule-editor-page/rule-editor-page').then((m) => m.RuleEditorPage),
  },
  {
    path: ':ruleId',
    title: 'Edit rule',
    loadComponent: () =>
      import('./rule-editor-page/rule-editor-page').then((m) => m.RuleEditorPage),
  },
];
