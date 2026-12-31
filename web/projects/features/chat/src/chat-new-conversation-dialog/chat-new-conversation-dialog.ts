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
  AuthStore,
  LanguageService,
  NotificationService,
  OrganizationApiService,
  OrganizationStore,
  injectMessages,
  type ChatConversationKind,
  type ChatVisibility,
  type OrganizationMember,
} from '@corelog/core';
import { Dialog } from '@corelog/ui/dialog';
import { SelectField } from '@corelog/ui/select-field';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';
import { Textarea } from 'primeng/textarea';
import { Subscription } from 'rxjs';

import { chatKindLabel } from '../chat-format';
import { ChatStore } from '../chat-store';
import { NEW_CONVERSATION_MESSAGES } from './chat-new-conversation-dialog.messages';

/** Longest name a group or channel can take (the API limit). */
const NAME_MAX = 120;
/** Longest topic a channel can take (the API limit). */
const TOPIC_MAX = 500;

/** Creates a direct message, a group or a channel in the active organization. */
@Component({
  selector: 'app-chat-new-conversation-dialog',
  imports: [Button, Dialog, FormsModule, InputText, SelectField, Textarea],
  templateUrl: './chat-new-conversation-dialog.html',
  styleUrl: './chat-new-conversation-dialog.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ChatNewConversationDialog {
  readonly open = input(false);
  readonly closed = output<void>();

  private readonly store = inject(ChatStore);
  private readonly auth = inject(AuthStore);
  private readonly organizations = inject(OrganizationStore);
  private readonly members = inject(OrganizationApiService);
  private readonly notify = inject(NotificationService);
  private peopleRequest?: Subscription;
  private readonly language = inject(LanguageService).language;
  protected readonly t = injectMessages(NEW_CONVERSATION_MESSAGES);

  protected readonly kinds = computed<readonly { value: ChatConversationKind; label: string }[]>(
    () => [
      { value: 'dm', label: chatKindLabel('dm', this.language()) },
      { value: 'group', label: chatKindLabel('group', this.language()) },
      { value: 'channel', label: chatKindLabel('channel', this.language()) },
    ],
  );
  protected readonly visibilities = computed<readonly { value: ChatVisibility; label: string }[]>(
    () => [
      { value: 'private', label: this.t().visibilityPrivate },
      { value: 'public', label: this.t().visibilityPublic },
    ],
  );
  protected readonly nameMax = NAME_MAX;
  protected readonly topicMax = TOPIC_MAX;

  protected readonly kind = signal<ChatConversationKind>('dm');
  protected readonly name = signal('');
  protected readonly topic = signal('');
  protected readonly visibility = signal<ChatVisibility>('private');
  /** Person chosen in the picker, before it is added to a group or used for a direct message. */
  protected readonly person = signal<string | null>(null);
  /** Group members chosen so far, in the order they were added. */
  protected readonly picked = signal<readonly string[]>([]);
  protected readonly people = signal<readonly OrganizationMember[]>([]);
  protected readonly saving = signal(false);

  /** Members the user can still pick: everyone but the signed-in user and those already picked. */
  protected readonly candidates = computed(() => {
    const me = this.auth.user()?.id ?? null;
    const taken = new Set(this.picked());
    return this.people()
      .filter((person) => person.userId !== me && !taken.has(person.userId))
      .map((person) => ({ value: person.userId, label: this.labelOf(person) }));
  });
  protected readonly pickedPeople = computed(() =>
    this.picked().map((id) => ({ id, label: this.nameOf(id) })),
  );
  protected readonly submitLabel = computed(() => {
    switch (this.kind()) {
      case 'dm':
        return this.t().openDirect;
      case 'group':
        return this.t().createGroup;
      case 'channel':
        return this.t().createChannel;
    }
  });
  protected readonly nameValid = computed(() => this.name().trim().length <= NAME_MAX);
  protected readonly canSubmit = computed(() => {
    if (this.saving()) return false;
    switch (this.kind()) {
      case 'dm':
        return this.person() !== null;
      case 'group':
        return this.picked().length > 0 && this.nameValid();
      case 'channel':
        return (
          this.name().trim().length > 0 &&
          this.nameValid() &&
          this.topic().trim().length <= TOPIC_MAX
        );
    }
  });

  constructor() {
    // Starts fresh each time the dialog opens, and reloads the people when the organization changes.
    effect(() => {
      const open = this.open();
      const organizationId = this.organizations.currentOrgId();
      untracked(() => {
        if (!open) return;
        this.resetForm();
        this.loadPeople(organizationId);
      });
    });
  }

  protected labelOf(person: OrganizationMember): string {
    return person.displayName || person.name;
  }

  protected addPerson(): void {
    const id = this.person();
    if (id === null || this.picked().includes(id)) return;
    this.picked.update((current) => [...current, id]);
    this.person.set(null);
  }

  protected removePerson(id: string): void {
    this.picked.update((current) => current.filter((item) => item !== id));
  }

  protected async submit(): Promise<void> {
    if (!this.canSubmit()) return;
    const kind = this.kind();
    const personId = this.person();
    this.saving.set(true);
    let created = false;
    if (kind === 'dm' && personId !== null) {
      created = await this.store.openDirect(personId);
    } else if (kind === 'group') {
      created = await this.store.createGroup(this.name(), this.picked());
    } else if (kind === 'channel') {
      created = await this.store.createChannel(this.name(), this.topic(), this.visibility());
    }
    this.saving.set(false);
    if (created) {
      this.closed.emit();
    }
  }

  private nameOf(id: string): string {
    const person = this.people().find((item) => item.userId === id);
    return person ? this.labelOf(person) : this.t().unnamedPerson;
  }

  private resetForm(): void {
    this.kind.set('dm');
    this.name.set('');
    this.topic.set('');
    this.visibility.set('private');
    this.person.set(null);
    this.picked.set([]);
  }

  private loadPeople(organizationId: string | null): void {
    this.peopleRequest?.unsubscribe();
    this.people.set([]);
    if (organizationId === null) return;
    this.peopleRequest = this.members.listMembers(organizationId).subscribe({
      next: (list) => this.people.set(list),
      error: (error: unknown) => this.notify.error(error),
    });
  }
}
