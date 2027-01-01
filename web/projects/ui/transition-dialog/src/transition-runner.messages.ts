import { defineMessages } from '@corelog/core';

export const TRANSITION_RUNNER_MESSAGES = defineMessages(
  {
    statusChanged: (name: string) => 'Estado cambiado a «' + name + '»',
  },
  {
    statusChanged: (name: string) => 'Status changed to «' + name + '»',
  },
);
