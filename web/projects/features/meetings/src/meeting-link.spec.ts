import { MEETING_INVITE_PREFIX, meetingJoinLink } from './meeting-link';

describe('meetingJoinLink', () => {
  it('builds the invitation address from the app origin and the room slug', () => {
    expect(meetingJoinLink('https://app.corelog.test', 'abcdefgh2345')).toBe(
      'https://app.corelog.test/m/abcdefgh2345',
    );
  });

  it('uses the /m/ prefix that the portal maps to the room screen', () => {
    expect(MEETING_INVITE_PREFIX).toBe('/m/');
  });
});
