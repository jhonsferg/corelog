import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  input,
  signal,
  untracked,
} from '@angular/core';
import { RouterLink } from '@angular/router';
import {
  IssueView,
  IssueViewApiService,
  IssueViewStore,
  NotificationService,
  PatchIssueInput,
  ProjectApiService,
  ProjectComponent,
  ProjectVersion,
  asApiError,
  ISSUE_STALE_CODE,
  issuePath,
  CatalogStore,
  LanguageService,
  injectMessages,
} from '@corelog/core';
import { FieldEditor, FieldEditorOption } from '@corelog/ui/field-editor';
import { FieldRow } from '@corelog/ui/field-row';
import { FieldView } from '@corelog/ui/field-view';
import { InlineEdit } from '@corelog/ui/inline-edit';
import { Section } from '@corelog/ui/section';
import { UserAvatar } from '@corelog/ui/user-avatar';
import { PickableUser } from '@corelog/ui/user-picker';
import { Button } from 'primeng/button';
import { firstValueFrom } from 'rxjs';

import { injectMemberNames } from '../hooks/member-names';
import { injectTeammateSearch } from '../hooks/teammate-search';
import { IssuePicker } from '../issue-picker/issue-picker';
import { exactDate, timeAgo } from '../shared/time';
import { ISSUE_FIELDS_MESSAGES } from './issue-fields-panel.messages';

/**
 * Side panel with every editable field of the issue besides status, priority and assignee: type,
 * labels, components, versions, parent, points, dates, flag and the custom fields of the project.
 * Each change is one partial update through the view store (optimistic, with rollback and the
 * stale-update message). Editability follows the permissions of the viewer and the archived flag.
 */
@Component({
  selector: 'app-issue-fields-panel',
  imports: [
    Button,
    FieldEditor,
    FieldRow,
    FieldView,
    InlineEdit,
    IssuePicker,
    RouterLink,
    Section,
    UserAvatar,
  ],
  templateUrl: './issue-fields-panel.html',
  styleUrl: './issue-fields-panel.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class IssueFieldsPanel {
  private readonly viewStore = inject(IssueViewStore);
  private readonly viewApi = inject(IssueViewApiService);
  private readonly projectApi = inject(ProjectApiService);
  private readonly catalog = inject(CatalogStore);
  private readonly notify = inject(NotificationService);
  private readonly language = inject(LanguageService).language;

  protected readonly t = injectMessages(ISSUE_FIELDS_MESSAGES);
  protected readonly names = injectMemberNames();
  protected readonly teammates = injectTeammateSearch();

  /** The project is archived: every field is read-only. */
  readonly archived = input(false);

  protected readonly view = this.viewStore.view;
  protected readonly labels = this.viewStore.labels;
  protected readonly components = signal<readonly ProjectComponent[]>([]);
  protected readonly versions = signal<readonly ProjectVersion[]>([]);
  protected readonly projectLabels = signal<readonly string[]>([]);
  protected readonly changingParent = signal(false);
  protected readonly parentPick = signal('');

  protected readonly canEdit = computed(() => !this.archived() && this.viewStore.can('edit_issue'));
  protected readonly lockedReason = computed(() =>
    this.archived() ? this.t().archivedReason : this.t().readOnlyReason,
  );

  protected readonly typeOptions = computed(() =>
    this.catalog.issueTypes().map((item) => ({ value: item.id, label: item.name })),
  );
  protected readonly componentOptions = computed<FieldEditorOption[]>(() =>
    this.components().map((item) => ({ id: item.id, label: item.name })),
  );
  protected readonly versionOptions = computed<FieldEditorOption[]>(() =>
    this.versions().map((item) => ({
      id: item.id,
      label: item.name,
      archived: item.archived,
    })),
  );
  protected readonly componentIds = computed(() => this.view()?.components.map((c) => c.id) ?? []);
  protected readonly fixVersionIds = computed(
    () => this.view()?.fixVersions.map((v) => v.id) ?? [],
  );
  protected readonly affectsVersionIds = computed(
    () => this.view()?.affectsVersions.map((v) => v.id) ?? [],
  );
  protected readonly pickableUsers = computed<PickableUser[]>(() => {
    const byId = new Map<string, PickableUser>();
    for (const member of this.names.members()) byId.set(member.id, { ...member });
    for (const user of this.teammates.results()) {
      byId.set(user.id, { id: user.id, name: user.name, email: user.email });
    }
    return Array.from(byId.values());
  });
  protected readonly labelHint = computed(() => {
    const known = this.projectLabels();
    return known.length > 0 ? this.t().existingLabels(known.slice(0, 8).join(', ')) : undefined;
  });

  protected readonly userName = (id: string): string => this.names.nameOf(id);
  protected readonly issuePathOf = issuePath;
  protected readonly ago = (iso: string): string => timeAgo(iso, this.language());
  protected readonly exact = (iso: string): string => exactDate(iso, this.language());

  constructor() {
    this.catalog.ensureLoaded();
    effect(() => {
      const projectId = this.view()?.projectId;
      if (projectId) untracked(() => this.loadProjectLists(projectId));
    });
  }

  protected async save(
    input: PatchIssueInput,
    preview: Partial<IssueView>,
    message: string,
  ): Promise<void> {
    try {
      await this.viewStore.patch(input, preview);
      this.notify.success(message);
    } catch (error) {
      const apiError = asApiError(error);
      this.notify.error(apiError.code === ISSUE_STALE_CODE ? this.t().staleMessage : apiError.message);
    }
  }

  protected readonly saveType = async (next: string | null): Promise<void> => {
    if (!next) throw new Error(this.t().typeRequired);
    try {
      await this.viewStore.patch({ issueTypeId: next });
      this.notify.success(this.t().typeUpdated);
    } catch (error) {
      throw new Error(this.messageOf(error), { cause: error });
    }
  };

  protected readonly saveStart = (next: string | null): Promise<void> =>
    this.saveInline({ startDate: next }, this.t().startUpdated);

  protected readonly saveDue = (next: string | null): Promise<void> =>
    this.saveInline({ dueDate: next }, this.t().dueUpdated);

  protected readonly savePoints = async (next: string | null): Promise<void> => {
    const text = next?.trim().replace(',', '.') ?? '';
    if (text === '') return this.saveInline({ storyPoints: null }, this.t().pointsUpdated);
    const points = Number(text);
    if (Number.isNaN(points) || points < 0 || points > 999.5 || (points * 2) % 1 !== 0) {
      throw new Error(this.t().pointsFormat);
    }
    return this.saveInline({ storyPoints: points }, this.t().pointsUpdated);
  };

  protected setFlag(flagged: unknown): void {
    void this.save(
      { flagged: flagged === true },
      { flagged: flagged === true },
      this.t().flagUpdated,
    );
  }

  protected setLabels(value: unknown): void {
    const labels = Array.isArray(value) ? value.map(String) : [];
    void this.save({ labels }, {}, this.t().labelsUpdated);
  }

  protected setComponents(value: unknown): void {
    const ids = Array.isArray(value) ? value.map(String) : [];
    const preview = {
      components: this.components()
        .filter((item) => ids.includes(item.id))
        .map((item) => ({ id: item.id, name: item.name })),
    };
    void this.save({ components: ids }, preview, this.t().componentsUpdated);
  }

  protected setVersions(kind: 'fix' | 'affects', value: unknown): void {
    const ids = Array.isArray(value) ? value.map(String) : [];
    const refs = this.versions()
      .filter((item) => ids.includes(item.id))
      .map((item) => ({ id: item.id, name: item.name }));
    if (kind === 'fix') {
      void this.save({ fixVersions: ids }, { fixVersions: refs }, this.t().versionsUpdated);
    } else {
      void this.save(
        { affectsVersions: ids },
        { affectsVersions: refs },
        this.t().versionsUpdated,
      );
    }
  }

  protected setCustom(fieldId: string, value: unknown): void {
    const view = this.view();
    if (!view) return;
    void this.save(
      { custom: { [fieldId]: value } },
      { custom: { ...view.custom, [fieldId]: value } },
      this.t().fieldUpdated,
    );
  }

  protected openParentPicker(): void {
    this.parentPick.set('');
    this.changingParent.set(true);
  }

  protected applyParent(id: string): void {
    this.parentPick.set(id);
    if (!id) return;
    this.changingParent.set(false);
    void this.save({ parentId: id }, {}, this.t().parentUpdated);
  }

  protected clearParent(): void {
    this.changingParent.set(false);
    void this.save({ parentId: null }, {}, this.t().parentRemoved);
  }

  protected customValue(fieldId: string): unknown {
    return this.view()?.custom[fieldId] ?? null;
  }

  private async saveInline(input: PatchIssueInput, message: string): Promise<void> {
    try {
      await this.viewStore.patch(input);
      this.notify.success(message);
    } catch (error) {
      throw new Error(this.messageOf(error), { cause: error });
    }
  }

  private messageOf(error: unknown): string {
    const apiError = asApiError(error);
    return apiError.code === ISSUE_STALE_CODE ? this.t().staleMessage : apiError.message;
  }

  private async loadProjectLists(projectId: string): Promise<void> {
    const [components, versions, labels] = await Promise.all([
      firstValueFrom(this.projectApi.listComponents(projectId)).catch(() => []),
      firstValueFrom(this.viewApi.listVersions(projectId)).catch(() => []),
      firstValueFrom(this.projectApi.listLabels(projectId)).catch(() => []),
    ]);
    this.components.set(components);
    this.versions.set(versions);
    this.projectLabels.set(labels.map((label) => label.name));
  }
}
