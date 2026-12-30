import type { HeroSlide } from '@corelog/ui/hero-carousel';

/** Which access screen the hero belongs to; each one has its own photographs and copy. */
export type AuthHeroVariant = 'login' | 'register' | 'invite' | 'security';

/** Headline in two lines with one highlighted word: `before` + `accent` + `after`. */
export interface AuthHeroCopy {
  readonly lineOne: string;
  readonly before: string;
  readonly accent: string;
  readonly after: string;
  readonly subtitle: string;
  readonly label: string;
  readonly slides: readonly HeroSlide[];
}

const IMAGES = '/images/auth';

export const AUTH_HERO: Readonly<Record<AuthHeroVariant, AuthHeroCopy>> = {
  login: {
    lineOne: 'All of your team’s work,',
    before: '',
    accent: 'light',
    after: ' and on time.',
    subtitle: 'Organize issues, boards and sprints in one place.',
    label: 'Teams working with CoreLog',
    slides: [
      {
        src: `${IMAGES}/auth-login-hero-1.webp`,
        caption: 'Plan with your team',
        position: '70% 50%',
      },
      { src: `${IMAGES}/auth-login-hero-2.webp`, caption: 'Prioritize what matters' },
      {
        src: `${IMAGES}/auth-login-hero-3.webp`,
        caption: 'Follow progress without extra meetings',
      },
      { src: `${IMAGES}/auth-login-hero-4.webp`, caption: 'Deliver on time, all together' },
    ],
  },
  register: {
    lineOne: 'Start with your team',
    before: 'en ',
    accent: 'minutes',
    after: '.',
    subtitle: 'Create your account and bring projects, boards and sprints together in one place.',
    label: 'Team gathered around a project',
    slides: [
      {
        src: `${IMAGES}/auth-register-hero.webp`,
        caption: 'Your workspace, ready in minutes',
      },
    ],
  },
  invite: {
    lineOne: 'Your team already',
    before: 'te ',
    accent: 'wait',
    after: '.',
    subtitle: 'Accept the invitation and join the work of your organization.',
    label: 'Team welcoming you',
    slides: [{ src: `${IMAGES}/auth-invite-hero.webp`, caption: 'Welcome aboard' }],
  },
  security: {
    lineOne: 'Your account,',
    before: '',
    accent: 'protected',
    after: '.',
    subtitle: 'We control who gets in and what each person can do.',
    label: 'Account security',
    slides: [{ src: `${IMAGES}/auth-security-hero.webp`, caption: 'Secure access' }],
  },
};
