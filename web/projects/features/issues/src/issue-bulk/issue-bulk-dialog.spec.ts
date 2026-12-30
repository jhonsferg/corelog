import { bulkFailureText } from './issue-bulk-dialog';

describe('bulkFailureText', () => {
  it('explains the usual refusals in Spanish', () => {
    expect(bulkFailureText({ issue: 'COR-1', code: 'issue.forbidden', message: 'x' })).toContain(
      'You do not have permission',
    );
    expect(bulkFailureText({ issue: 'COR-1', code: 'issue.not_found', message: 'x' })).toContain(
      'no longer exists',
    );
    expect(
      bulkFailureText({ issue: 'COR-1', code: 'issue.move_mapping_required', message: 'x' }),
    ).toContain('does not accept');
  });

  it('falls back to the server message and then to a generic one', () => {
    expect(bulkFailureText({ issue: 'COR-1', code: 'other', message: 'Server message' })).toBe(
      'Server message',
    );
    expect(bulkFailureText({ issue: 'COR-1', code: 'other', message: '' })).toBe(
      'Could not change.',
    );
  });
});
