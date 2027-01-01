import { Injectable, inject } from '@angular/core';
import { Observable, catchError, throwError } from 'rxjs';

import type { ApiError } from '../models/api-error.model';
import type {
  AgileSprint,
  CompleteSprintInput,
  CreateAgileSprintInput,
  SprintCompletion,
  SprintReport,
  StartSprintInput,
  UpdateAgileSprintInput,
} from '../models/sprint-v2.model';
import { SprintV2ApiService } from '../services/api/sprint-v2-api.service';
import { asApiError } from '../utils/api-error';
import { AsyncState } from './async-state';
import { resetOnLogout } from './session-scoped';
import { currentLanguage, defineMessages } from '../i18n/language.service';

const SPRINT_V2_MESSAGES = defineMessages(
  {
    alreadyActive: 'Ya hay un sprint activo en el proyecto. Complétalo antes de iniciar otro.',
    empty: 'El sprint no tiene incidencias. Añade alguna o inícialo igualmente.',
    closed: 'El sprint ya está cerrado y no admite cambios.',
    notPlanned: 'Solo se pueden eliminar sprints planificados.',
    archived: 'El proyecto está archivado y es de solo lectura.',
    forbidden: 'Solo quien gestiona los sprints puede hacer este cambio.',
    failed: 'No se pudo completar la acción. Intenta de nuevo.',
  },
  {
    alreadyActive:
      'There is already an active sprint in the project. Complete it before starting another.',
    empty: 'The sprint has no issues. Add some or start it anyway.',
    closed: 'The sprint is already closed and does not accept changes.',
    notPlanned: 'Only planned sprints can be deleted.',
    archived: 'The project is archived and read-only.',
    forbidden: 'Only whoever manages the sprints can make this change.',
    failed: 'The action could not be completed. Try again.',
  },
);

/** Spanish message for a failed sprint action, by the code of the server answer. */
export function sprintErrorMessage(error: ApiError): string {
  switch (error.code) {
    case 'sprint.already_active':
      return SPRINT_V2_MESSAGES.alreadyActive[currentLanguage()];
    case 'sprint.empty':
      return SPRINT_V2_MESSAGES.empty[currentLanguage()];
    case 'sprint.closed':
      return SPRINT_V2_MESSAGES.closed[currentLanguage()];
    case 'sprint.not_planned':
      return SPRINT_V2_MESSAGES.notPlanned[currentLanguage()];
    case 'project.archived':
      return SPRINT_V2_MESSAGES.archived[currentLanguage()];
    default:
      if (error.status === 403) return SPRINT_V2_MESSAGES.forbidden[currentLanguage()];
      if (error.status === 422 && error.details[0]?.message) return error.details[0].message;
      return SPRINT_V2_MESSAGES.failed[currentLanguage()];
  }
}

/** Sprints of a project, the sprint report and the sprint lifecycle actions. */
@Injectable({ providedIn: 'root' })
export class SprintPlanStore {
  private readonly api = inject(SprintV2ApiService);

  readonly sprints = new AsyncState<AgileSprint[]>();
  readonly report = new AsyncState<SprintReport>();

  constructor() {
    resetOnLogout(() => {
      this.sprints.reset();
      this.report.reset();
    });
  }

  loadSprints(projectId: string): void {
    this.sprints.load(this.api.list(projectId));
  }

  loadReport(sprintId: string): void {
    this.report.load(this.api.report(sprintId));
  }

  create(projectId: string, input: CreateAgileSprintInput): Observable<AgileSprint> {
    return this.api.create(projectId, input).pipe(catchError(rethrow));
  }

  update(sprintId: string, input: UpdateAgileSprintInput): Observable<AgileSprint> {
    return this.api.update(sprintId, input).pipe(catchError(rethrow));
  }

  start(sprintId: string, input: StartSprintInput): Observable<AgileSprint> {
    return this.api.start(sprintId, input).pipe(catchError(rethrow));
  }

  complete(sprintId: string, input: CompleteSprintInput): Observable<SprintCompletion> {
    return this.api.complete(sprintId, input).pipe(catchError(rethrow));
  }

  delete(sprintId: string): Observable<void> {
    return this.api.delete(sprintId).pipe(catchError(rethrow));
  }
}

function rethrow(error: unknown): Observable<never> {
  return throwError(() => asApiError(error));
}
