import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  KanbanApiService,
  NotificationService,
  OrganizationApiService,
  TeamApiService,
  injectMessages,
  type KanbanBoard,
  type KanbanMember,
  type KanbanRole,
  type KanbanTeam,
  type KanbanTeamRole,
  type OrganizationMember,
  type Team,
} from '@corelog/core';
import { Dialog } from '@corelog/ui/dialog';
import { SelectField } from '@corelog/ui/select-field';
import { Button } from 'primeng/button';
import { Observable } from 'rxjs';

import { MEMBERS_MESSAGES } from './members-dialog.messages';

/**
 * People and teams with a role on the board. Only owners change them. A team gives its role to each of its
 * members and is never an owner.
 */
@Component({
  selector: 'app-members-dialog',
  imports: [Button, Dialog, FormsModule, SelectField],
  templateUrl: './members-dialog.html',
  styleUrl: './members-dialog.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MembersDialog {
  readonly open = input(false);
  readonly board = input.required<KanbanBoard>();
  /** The roles changed, so what the signed-in user may do can be different. */
  readonly changed = output<void>();
  readonly closed = output<void>();

  private readonly api = inject(KanbanApiService);
  private readonly organizations = inject(OrganizationApiService);
  private readonly teams = inject(TeamApiService);
  private readonly notify = inject(NotificationService);

  protected readonly t = injectMessages(MEMBERS_MESSAGES);
  protected readonly members = signal<KanbanMember[]>([]);
  protected readonly boardTeams = signal<KanbanTeam[]>([]);
  private readonly people = signal<OrganizationMember[]>([]);
  private readonly organizationTeams = signal<Team[]>([]);
  protected readonly newUser = signal<string | null>(null);
  protected readonly newRole = signal<KanbanRole>('editor');
  protected readonly newTeam = signal<string | null>(null);
  protected readonly newTeamRole = signal<KanbanTeamRole>('viewer');

  protected readonly owner = computed(() => this.board().role === 'owner');
  protected readonly candidates = computed(() => {
    const present = new Set(this.members().map((member) => member.userId));
    return this.people()
      .filter((person) => !present.has(person.userId))
      .map((person) => ({
        value: person.userId,
        label: person.displayName || person.name,
      }));
  });
  protected readonly teamCandidates = computed(() => {
    const granted = new Set(this.boardTeams().map((team) => team.teamId));
    return this.organizationTeams()
      .filter((team) => !granted.has(team.id))
      .map((team) => ({ value: team.id, label: team.name }));
  });
  protected readonly roles = computed(() => [
    { value: 'owner', label: this.t().roleOwner },
    { value: 'editor', label: this.t().roleEditor },
    { value: 'commenter', label: this.t().roleCommenter },
    { value: 'viewer', label: this.t().roleViewer },
  ]);
  protected readonly teamRoles = computed(() =>
    this.roles().filter((role) => role.value !== 'owner'),
  );

  constructor() {
    effect(() => {
      if (!this.open()) return;
      untracked(() => {
        this.newUser.set(null);
        this.newTeam.set(null);
        this.load();
        if (this.owner()) {
          this.organizations.listMembers(this.board().organizationId).subscribe({
            next: (people) => this.people.set(people),
            error: (error: unknown) => this.notify.error(error),
          });
          this.teams.list().subscribe({
            next: (teams) => this.organizationTeams.set(teams),
            error: (error: unknown) => this.notify.error(error),
          });
        }
      });
    });
  }

  protected add(): void {
    const user = this.newUser();
    if (user === null) return;
    this.apply(this.api.setMember(this.board().id, user, this.newRole()));
    this.newUser.set(null);
  }

  protected setRole(member: KanbanMember, role: string | null): void {
    if (role === null || role === member.role) return;
    this.apply(this.api.setMember(this.board().id, member.userId, role as KanbanRole));
  }

  protected remove(member: KanbanMember): void {
    this.apply(this.api.removeMember(this.board().id, member.userId));
  }

  protected addTeam(): void {
    const team = this.newTeam();
    if (team === null) return;
    this.apply(this.api.setTeam(this.board().id, team, this.newTeamRole()));
    this.newTeam.set(null);
  }

  protected setTeamRole(team: KanbanTeam, role: string | null): void {
    if (role === null || role === team.role) return;
    this.apply(this.api.setTeam(this.board().id, team.teamId, role as KanbanTeamRole));
  }

  protected removeTeam(team: KanbanTeam): void {
    this.apply(this.api.removeTeam(this.board().id, team.teamId));
  }

  protected roleLabel(role: KanbanRole): string {
    return this.roles().find((option) => option.value === role)?.label ?? role;
  }

  private apply(change: Observable<void>): void {
    change.subscribe({
      next: () => {
        this.load();
        this.changed.emit();
      },
      error: (error: unknown) => {
        this.notify.error(error);
        // Shows the roles the server kept.
        this.load();
      },
    });
  }

  private load(): void {
    this.api.listMembers(this.board().id).subscribe({
      next: (members) => this.members.set(members),
      error: (error: unknown) => this.notify.error(error),
    });
    this.api.listTeams(this.board().id).subscribe({
      next: (teams) => this.boardTeams.set(teams),
      error: (error: unknown) => this.notify.error(error),
    });
  }
}
