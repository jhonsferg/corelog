import { Injectable, inject } from '@angular/core';
import { Router } from '@angular/router';
import { firstValueFrom } from 'rxjs';

import type { NotificationAction, NotificationData } from '../models/notification.model';
import { currentLanguage, defineMessages } from '../i18n/language.service';
import { AccountSecurityApiService } from './api/account-security-api.service';
import { NotificationService } from './notification.service';

/** Page with the sessions and the password of the account. */
export const SECURITY_PAGE = '/profile/security';

export const SECURITY_ALERT_MESSAGES = defineMessages(
  {
    notMe: 'No fui yo',
    viewSessions: 'Ver mis sesiones',
    secured: 'Cerramos la sesión desconocida. Te recomendamos cambiar tu contraseña.',
  },
  {
    notMe: 'It was not me',
    viewSessions: 'View my sessions',
    secured: 'We closed the unknown session. We recommend changing your password.',
  },
);

/** The two actions of a new-login alert. */
export const NOT_ME_LABEL = SECURITY_ALERT_MESSAGES.es.notMe;
export const VIEW_SESSIONS_LABEL = SECURITY_ALERT_MESSAGES.es.viewSessions;

/** What the user can do about a new-login alert, shared by the alert banner and the notification list. */
@Injectable({ providedIn: 'root' })
export class SecurityAlertActions {
  private readonly accountApi = inject(AccountSecurityApiService);
  private readonly router = inject(Router);
  private readonly notifications = inject(NotificationService);

  /** The actions the server attached, or the two standard ones when it sent none. */
  actionsOf(data: NotificationData | null | undefined): readonly NotificationAction[] {
    if (data?.actions?.length) {
      return data.actions;
    }
    const texts = SECURITY_ALERT_MESSAGES[currentLanguage()];
    return [
      { label: texts.notMe, method: 'DELETE' },
      { label: texts.viewSessions, link: SECURITY_PAGE },
    ];
  }

  /** True for the action that closes the unknown session. */
  isNotMe(action: NotificationAction): boolean {
    return action.method?.toUpperCase() === 'DELETE';
  }

  /** Closes the session that was just opened. Returns false (and shows the error) when it fails. */
  async notMe(sessionId: string | null | undefined): Promise<boolean> {
    if (!sessionId) {
      return false;
    }
    try {
      await firstValueFrom(this.accountApi.revokeSession(sessionId));
      return true;
    } catch (error) {
      this.notifications.error(error);
      return false;
    }
  }

  /** Goes to the sessions page, or to the link the action carries. */
  open(link?: string): void {
    void this.router.navigateByUrl(link || SECURITY_PAGE);
  }

  /** Closes the unknown session and, on success, confirms and sends the user to change the password. */
  async notMeAndSecure(sessionId: string | null | undefined): Promise<void> {
    if (await this.notMe(sessionId)) {
      this.notifications.success(SECURITY_ALERT_MESSAGES[currentLanguage()].secured);
      this.open();
    }
  }
}
