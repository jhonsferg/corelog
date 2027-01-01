import {
  WEEKDAY_CODES,
  WEEKDAY_LABEL,
  WEEKDAY_SHORT,
  defineMessages,
  summarizeRecurrence,
  type RecurrenceFreq,
  type RecurrenceSpec,
  type WeekdayCode,
} from '@corelog/core';

const EN_DAY: Readonly<Record<WeekdayCode, string>> = {
  MO: 'Monday',
  TU: 'Tuesday',
  WE: 'Wednesday',
  TH: 'Thursday',
  FR: 'Friday',
  SA: 'Saturday',
  SU: 'Sunday',
};

const EN_DAY_PLURAL: Readonly<Record<WeekdayCode, string>> = {
  MO: 'Mondays',
  TU: 'Tuesdays',
  WE: 'Wednesdays',
  TH: 'Thursdays',
  FR: 'Fridays',
  SA: 'Saturdays',
  SU: 'Sundays',
};

const EN_SHORT: Readonly<Record<WeekdayCode, string>> = {
  MO: 'M',
  TU: 'T',
  WE: 'W',
  TH: 'T',
  FR: 'F',
  SA: 'S',
  SU: 'S',
};

/** Singular and plural unit names, by frequency. */
const EN_UNIT: Readonly<Record<RecurrenceFreq, readonly [string, string]>> = {
  NONE: ['', ''],
  DAILY: ['day', 'days'],
  WEEKLY: ['week', 'weeks'],
  MONTHLY: ['month', 'months'],
  YEARLY: ['year', 'years'],
};

/** "a", "a and b", "a, b and c". */
function listEn(items: readonly string[]): string {
  if (items.length <= 1) return items.join('');
  return `${items.slice(0, -1).join(', ')} and ${items[items.length - 1]}`;
}

function summaryEn(spec: RecurrenceSpec): string {
  if (spec.freq === 'NONE') return 'Does not repeat';
  const n = spec.interval;
  const [singular, plural] = EN_UNIT[spec.freq];
  let text = n === 1 ? `Every ${singular}` : `Every ${n} ${plural}`;
  if (spec.freq === 'WEEKLY') {
    const days = WEEKDAY_CODES.filter((code) => spec.weekdays.includes(code));
    if (days.length === 1) text += ` on ${EN_DAY[days[0]]}`;
    else if (days.length > 1) text += ` on ${listEn(days.map((code) => EN_DAY_PLURAL[code]))}`;
  }
  if (spec.end.kind === 'count') {
    text += spec.end.count === 1 ? ', 1 time' : `, ${spec.end.count} times`;
  } else if (spec.end.kind === 'until') {
    const date = new Date(`${spec.end.date}T00:00:00`).toLocaleDateString('en-US', {
      day: 'numeric',
      month: 'long',
      year: 'numeric',
    });
    text += `, until ${date}`;
  }
  return text;
}

export const RECURRENCE_EDITOR_MESSAGES = defineMessages(
  {
    repeat: 'Repetición',
    every: 'Cada',
    interval: 'Intervalo de repetición',
    weekdaysGroup: 'Días de la semana',
    ends: 'Termina',
    never: 'Nunca',
    after: 'Después de',
    countLabel: 'Número de repeticiones',
    times: 'veces',
    onDate: 'El',
    untilLabel: 'Fecha de fin de la repetición',
    frequencies: [
      { value: 'NONE', label: 'No se repite' },
      { value: 'DAILY', label: 'Cada día' },
      { value: 'WEEKLY', label: 'Cada semana' },
      { value: 'MONTHLY', label: 'Cada mes' },
      { value: 'YEARLY', label: 'Cada año' },
    ],
    units: {
      NONE: '',
      DAILY: 'días',
      WEEKLY: 'semanas',
      MONTHLY: 'meses',
      YEARLY: 'años',
    } as Readonly<Record<RecurrenceFreq, string>>,
    weekdayLabel: { ...WEEKDAY_LABEL } as Readonly<Record<WeekdayCode, string>>,
    weekdayShort: { ...WEEKDAY_SHORT } as Readonly<Record<WeekdayCode, string>>,
    summary: (spec: RecurrenceSpec) => summarizeRecurrence(spec),
  },
  {
    repeat: 'Repeat',
    every: 'Every',
    interval: 'Repeat interval',
    weekdaysGroup: 'Days of the week',
    ends: 'Ends',
    never: 'Never',
    after: 'After',
    countLabel: 'Number of repetitions',
    times: 'times',
    onDate: 'On',
    untilLabel: 'End date of the repetition',
    frequencies: [
      { value: 'NONE', label: 'Does not repeat' },
      { value: 'DAILY', label: 'Every day' },
      { value: 'WEEKLY', label: 'Every week' },
      { value: 'MONTHLY', label: 'Every month' },
      { value: 'YEARLY', label: 'Every year' },
    ],
    units: {
      NONE: '',
      DAILY: 'days',
      WEEKLY: 'weeks',
      MONTHLY: 'months',
      YEARLY: 'years',
    } as Readonly<Record<RecurrenceFreq, string>>,
    weekdayLabel: EN_DAY as Readonly<Record<WeekdayCode, string>>,
    weekdayShort: EN_SHORT as Readonly<Record<WeekdayCode, string>>,
    summary: summaryEn,
  },
);
