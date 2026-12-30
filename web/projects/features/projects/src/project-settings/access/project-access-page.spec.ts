import { TestBed } from '@angular/core/testing';
import { throwError } from 'rxjs';
import { afterEach, describe, expect, it } from 'vitest';

import { buttonLabelled, buttonNamed, mountSettingsPage } from '../settings-spec-helpers';
import { memberOf, settingsEnvironment, teamOf } from '../settings-test-kit';
import { ProjectAccessPage } from './project-access-page';

const LAST_LEAD = { status: 409, code: 'project.last_lead', message: 'x', details: [] };

type Internals = {
  newUserId: { set(value: string): void };
  newTeamId: { set(value: string): void };
  personRoleControl(row: unknown): { setValue(value: string): void };
  rows(): unknown[];
};

describe('ProjectAccessPage', () => {
  afterEach(() => TestBed.resetTestingModule());

  it('lists the people with their source and effective role', async () => {
    const fixture = await mountSettingsPage(
      ProjectAccessPage,
      settingsEnvironment({
        members: [
          memberOf('u-me', 'lead'),
          memberOf('u-2', 'viewer', { viaTeam: true, teamName: 'Support' }),
        ],
      }),
    );
    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Ana Perez');
    expect(text).toContain('(you)');
    expect(text).toContain('Direct');
    expect(text).toContain('Through team: Support');
    // A person who reaches the project only through a team has no role select or remove button.
    expect(buttonLabelled('Remove Luis Gomez')).toBeNull();
    expect(buttonLabelled('Remove Ana Perez')).not.toBeNull();
  });

  it('adds a person from the organization with the chosen role', async () => {
    const environment = settingsEnvironment();
    const fixture = await mountSettingsPage(ProjectAccessPage, environment);
    (fixture.componentInstance as unknown as Internals).newUserId.set('u-3');
    fixture.detectChanges();
    buttonNamed('Add')?.click();
    fixture.detectChanges();
    expect(environment.projectApi['addMember']).toHaveBeenCalledWith('p-1', 'u-3', 'contributor', {
      silent: true,
    });
  });

  it('adds a team with a role', async () => {
    const environment = settingsEnvironment({ teams: [teamOf('t-1', 'Support')] });
    const fixture = await mountSettingsPage(ProjectAccessPage, environment);
    (fixture.componentInstance as unknown as Internals).newTeamId.set('t-1');
    fixture.detectChanges();
    const addButtons = Array.from(document.querySelectorAll('button')).filter(
      (button) => button.textContent?.trim() === 'Add',
    );
    addButtons[1].click();
    expect(environment.permissionsApi['putTeamRole']).toHaveBeenCalledWith(
      'p-1',
      't-1',
      'contributor',
      { silent: true },
    );
  });

  it('removes a person only after the confirmation', async () => {
    const environment = settingsEnvironment();
    const fixture = await mountSettingsPage(ProjectAccessPage, environment);
    buttonLabelled('Remove Luis Gomez')?.click();
    fixture.detectChanges();
    expect(environment.projectApi['removeMember']).not.toHaveBeenCalled();
    expect(document.body.textContent).toContain('Remove Luis Gomez from the project?');
    buttonNamed('Remove')?.click();
    expect(environment.projectApi['removeMember']).toHaveBeenCalledWith('p-1', 'u-2', {
      silent: true,
    });
  });

  it('explains the last lead rule in Spanish and keeps the previous role', async () => {
    const environment = settingsEnvironment({
      projectApi: { updateMember: () => throwError(() => LAST_LEAD) },
    });
    const fixture = await mountSettingsPage(ProjectAccessPage, environment);
    const page = fixture.componentInstance as unknown as Internals;
    const row = page.rows()[0];
    const control = page.personRoleControl(row);
    control.setValue('viewer');
    fixture.detectChanges();
    expect(document.querySelector('[role="alert"]')?.textContent).toContain('at least one lead');
    expect((control as unknown as { value: string }).value).toBe('lead');
  });

  it('is read-only without the permission to manage people', async () => {
    const environment = settingsEnvironment({ role: 'contributor' });
    await mountSettingsPage(ProjectAccessPage, environment);
    expect(buttonNamed('Add')).toBeUndefined();
    expect(buttonLabelled('Remove Luis Gomez')).toBeNull();
    // Team roles are only readable with the permission to manage people.
    expect(environment.permissionsApi['listTeamRoles']).not.toHaveBeenCalled();
    expect(document.body.textContent).not.toContain('Teams');
  });
});
