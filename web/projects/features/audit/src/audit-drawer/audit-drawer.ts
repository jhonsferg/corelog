import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { auditDiff, injectMessages, type AuditEntry } from '@corelog/core';
import { SidePanel } from '@corelog/ui/side-panel';

import { AUDIT_DRAWER_MESSAGES } from './audit-drawer.messages';

/** Detail of one audit entry: who, when, from where and what changed, shown as text only. */
@Component({
  selector: 'app-audit-drawer',
  imports: [SidePanel],
  templateUrl: './audit-drawer.html',
  styleUrl: './audit-drawer.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AuditDrawer {
  readonly entry = input<AuditEntry | null>(null);
  readonly closeRequested = output<void>();

  protected readonly t = injectMessages(AUDIT_DRAWER_MESSAGES);
  protected readonly rows = computed(() => {
    const entry = this.entry();
    return entry ? auditDiff(entry.before, entry.after) : [];
  });
  protected readonly changedRows = computed(() =>
    this.rows().filter((row) => row.change !== 'same'),
  );
  protected readonly unchangedCount = computed(
    () => this.rows().length - this.changedRows().length,
  );

  protected get changeLabel(): (typeof AUDIT_DRAWER_MESSAGES)['es']['change'] {
    return this.t().change;
  }

  protected formatDate(iso: string): string {
    return new Date(iso).toLocaleString(this.t().locale, {
      dateStyle: 'full',
      timeStyle: 'medium',
    });
  }
}
