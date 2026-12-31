/** Path prefix of the public invitation links of rooms; the portal maps it to the room screen. */
export const MEETING_INVITE_PREFIX = '/m/';

/** Address that invites people to a room: the origin of this app, then /m/ and the room slug. */
export function meetingJoinLink(origin: string, slug: string): string {
  return `${origin}${MEETING_INVITE_PREFIX}${slug}`;
}
