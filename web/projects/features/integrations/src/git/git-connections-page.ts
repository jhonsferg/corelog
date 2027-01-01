import { DatePipe } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  signal,
  untracked,
} from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import {
  CurrentProjectStore,
  GitConnectionApiService,
  NotificationService,
  asApiError,
  injectMessages,
  type CreatedGitConnection,
  type GitConnection,
  type GitProvider,
} from '@corelog/core';
import { ConfirmModal } from '@corelog/ui/confirm-modal';
import { Dialog } from '@corelog/ui/dialog';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { Section, SectionActions } from '@corelog/ui/section';
import { SecretReveal } from '@corelog/ui/secret-reveal';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';
import { Select } from 'primeng/select';
import { firstValueFrom } from 'rxjs';

import { GIT_CONNECTIONS_PAGE_MESSAGES } from './git-connections-page.messages';

type LoadStatus = 'loading' | 'ready' | 'error';

/**
 * Git connections of the project: the list, the creation of a GitHub or GitLab connection and its deletion.
 * The webhook URL and the signing secret come back from the creation only; they are shown once, with the
 * setup steps for the provider, and the secret leaves the page when the dialog closes. Project managers only.
 */
@Component({
  selector: 'app-git-connections-page',
  imports: [
    Button,
    ConfirmModal,
    DatePipe,
    Dialog,
    ErrorState,
    InputText,
    LoadingSkeleton,
    ReactiveFormsModule,
    Section,
    SectionActions,
    SecretReveal,
    Select,
  ],
  templateUrl: './git-connections-page.html',
  styleUrl: './git-connections-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class GitConnectionsPage {
  private readonly api = inject(GitConnectionApiService);
  private readonly current = inject(CurrentProjectStore);
  private readonly notifications = inject(NotificationService);

  protected readonly t = injectMessages(GIT_CONNECTIONS_PAGE_MESSAGES);

  protected readonly status = signal<LoadStatus>('loading');
  protected readonly connections = signal<readonly GitConnection[]>([]);

  /** Project managers (leads and organization administrators) see and change the connections. */
  protected readonly canManage = computed(() => this.current.can('manage_members'));
  protected readonly archived = this.current.isArchived;
  protected readonly writable = computed(() => this.canManage() && !this.archived());

  protected readonly providerOptions = computed<{ value: GitProvider; label: string }[]>(() => [
    { value: 'github', label: this.t().providers.github },
    { value: 'gitlab', label: this.t().providers.gitlab },
  ]);

  protected readonly formOpen = signal(false);
  protected readonly saving = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly form = new FormGroup({
    provider: new FormControl<GitProvider | null>(null, { validators: [Validators.required] }),
    name: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(120)],
    }),
  });

  /** Result of the last creation, shown once in the setup dialog. */
  protected readonly created = signal<CreatedGitConnection | null>(null);

  protected readonly deleting = signal<GitConnection | null>(null);
  protected readonly removing = signal(false);

  constructor() {
    effect(() => {
      const id = this.current.projectId();
      if (id && this.canManage()) untracked(() => void this.load(id));
    });
  }

  protected providerLabel(provider: GitProvider): string {
    return this.t().providers[provider];
  }

  protected retry(): void {
    const id = this.current.projectId();
    if (id) void this.load(id);
  }

  protected openForm(): void {
    this.error.set(null);
    this.form.reset({ provider: null, name: '' });
    this.formOpen.set(true);
  }

  protected async create(): Promise<void> {
    const projectId = this.current.projectId();
    const provider = this.form.controls.provider.value;
    if (!projectId || !provider || this.form.invalid || this.saving()) return;
    this.saving.set(true);
    this.error.set(null);
    try {
      const result = await firstValueFrom(
        this.api.create(projectId, {
          provider,
          name: this.form.controls.name.value.trim(),
        }),
      );
      this.connections.update((list) => [...list, result.connection]);
      this.formOpen.set(false);
      this.created.set(result);
    } catch (error) {
      this.error.set(asApiError(error).message);
    } finally {
      this.saving.set(false);
    }
  }

  protected async copyUrl(url: string): Promise<void> {
    try {
      await navigator.clipboard.writeText(url);
      this.notifications.success(this.t().copied);
    } catch {
      this.notifications.info(this.t().copyFailed);
    }
  }

  protected async remove(): Promise<void> {
    const projectId = this.current.projectId();
    const target = this.deleting();
    if (!projectId || !target || this.removing()) return;
    this.removing.set(true);
    try {
      await firstValueFrom(this.api.remove(projectId, target.id));
      this.connections.update((list) => list.filter((item) => item.id !== target.id));
      this.notifications.success(this.t().deleted(target.name));
      this.deleting.set(null);
    } catch (error) {
      this.notifications.error(asApiError(error));
    } finally {
      this.removing.set(false);
    }
  }

  private async load(projectId: string): Promise<void> {
    this.status.set('loading');
    try {
      this.connections.set(await firstValueFrom(this.api.list(projectId)));
      this.status.set('ready');
    } catch {
      this.status.set('error');
    }
  }
}
