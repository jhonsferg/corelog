import { HttpErrorResponse } from '@angular/common/http';
import { describe, expect, it } from 'vitest';

import { settingsErrorMessage } from './settings-copy';

const error = (status: number, code: string, message = 'server text') => ({
  status,
  code,
  message,
  details: [],
});

describe('settingsErrorMessage', () => {
  it('explains the last lead rule in Spanish', () => {
    expect(settingsErrorMessage(error(409, 'project.last_lead'), 'x')).toContain(
      'at least one lead',
    );
  });

  it('uses the server text for unknown codes and the fallback when there is none', () => {
    expect(settingsErrorMessage(error(422, 'other.code'), 'x')).toBe('server text');
    expect(settingsErrorMessage(error(500, 'other.code', ' '), 'Failed')).toBe('Failed');
  });

  it('explains a missing permission', () => {
    expect(settingsErrorMessage(error(403, 'http.403'), 'x')).toContain(
      'You do not have permission',
    );
    expect(settingsErrorMessage(new HttpErrorResponse({ status: 403 }), 'x')).toContain(
      'You do not have permission',
    );
  });
});
