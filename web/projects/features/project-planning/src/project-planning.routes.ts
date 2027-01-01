import { Routes } from '@angular/router';
import { injectMessages } from '@corelog/core';

import { PROJECT_PLANNING_ROUTE_MESSAGES } from './project-planning.messages';

/**
 * Planning screens of a project: board, backlog, sprints and the report of a sprint. They are children of
 * the project workspace, which provides the project id through its `:id` route parameter.
 */
export const PROJECT_PLANNING_ROUTES: Routes = [
  {
    path: 'board',
    title: () => injectMessages(PROJECT_PLANNING_ROUTE_MESSAGES)().board,
    loadComponent: () => import('./board/project-board-page').then((m) => m.ProjectBoardPage),
  },
  {
    path: 'backlog',
    title: () => injectMessages(PROJECT_PLANNING_ROUTE_MESSAGES)().backlog,
    loadComponent: () => import('./backlog/project-backlog-page').then((m) => m.ProjectBacklogPage),
  },
  {
    path: 'sprints',
    title: () => injectMessages(PROJECT_PLANNING_ROUTE_MESSAGES)().sprints,
    loadComponent: () => import('./sprints/project-sprints-page').then((m) => m.ProjectSprintsPage),
  },
  {
    path: 'sprints/:id/report',
    title: () => injectMessages(PROJECT_PLANNING_ROUTE_MESSAGES)().sprintReport,
    loadComponent: () => import('./sprints/sprint-report-page').then((m) => m.SprintReportPage),
  },
];
