import { defineMessages } from '@corelog/core';

/** Words and layout of the values of a report: yes and no, percents and dates. */
export const REPORT_FORMAT_MESSAGES = defineMessages(
  {
    yes: 'Sí',
    no: 'No',
    percent: (text: string) => `${text} %`,
    date: (year: string, month: string, day: string) => `${day}/${month}/${year}`,
  },
  {
    yes: 'Yes',
    no: 'No',
    percent: (text: string) => `${text}%`,
    date: (year: string, month: string, day: string) => `${month}/${day}/${year}`,
  },
);
