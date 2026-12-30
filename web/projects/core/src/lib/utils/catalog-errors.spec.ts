import { catalogErrorMessage } from './catalog-errors';

const error = (code: string, message = 'server') => ({
  status: 409,
  code,
  message,
  details: [],
});

describe('catalogErrorMessage', () => {
  it('translates the codes of the protections', () => {
    expect(catalogErrorMessage(error('catalog.in_use'), 'x')).toContain('Some issues');
    expect(catalogErrorMessage(error('catalog.last_required_item'), 'x')).toContain('required');
    expect(catalogErrorMessage(error('project.issue_types_required'), 'x')).toContain('subtask');
  });

  it('uses the server text for unknown codes and the fallback for other failures', () => {
    expect(catalogErrorMessage(error('other.code', 'server text'), 'x')).toBe('server text');
    expect(catalogErrorMessage(new Error('boom'), 'fallback')).toBe('fallback');
  });
});
