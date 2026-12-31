import type { GadgetData } from '@corelog/core';
import type { ChartCardSeries, ChartCardType, ChartTable } from '@corelog/ui/chart-card';

import { GADGET_CHART_MESSAGES, GadgetChartTexts } from './gadget-chart-model.messages';
import { formatShortDay, groupLabel } from './gadget-format';
import { GADGET_FORMAT_MESSAGES, GadgetFormatTexts } from './gadget-format.messages';

/** Everything a chart card needs to draw a chart gadget. */
export interface ChartModel {
  readonly chartType: ChartCardType;
  readonly labels: readonly string[];
  readonly series: readonly ChartCardSeries[];
  readonly table: ChartTable;
  readonly isEmpty: boolean;
  readonly emptyText: string;
  readonly emptyDescription: string;
}

const STATUS_COLORS: Readonly<Record<string, string>> = {
  todo: 'var(--cl-cat-todo)',
  in_progress: 'var(--cl-cat-progress)',
  done: 'var(--cl-cat-done)',
};

/** Whether the type of a gadget is drawn as a chart (the others are lists, tables or text). */
export function isChartGadget(type: string): boolean {
  return (
    type === 'issue_statistics' ||
    type === 'pie' ||
    type === 'created_vs_resolved' ||
    type === 'sprint_burndown'
  );
}

/** Maps the data of a chart gadget to the inputs of the chart card; null for the other types. */
export function toChartModel(
  content: GadgetData,
  texts: GadgetChartTexts = GADGET_CHART_MESSAGES.es,
  format: GadgetFormatTexts = GADGET_FORMAT_MESSAGES.es,
): ChartModel | null {
  switch (content.type) {
    case 'issue_statistics':
    case 'pie': {
      const data = content.data;
      const groups = [...data.groups];
      if (data.other > 0) groups.push({ key: '__other', label: texts.other, count: data.other });
      const labels = groups.map((group) => groupLabel(group.label, format));
      const colors =
        data.groupBy === 'status' ? groups.map((g) => STATUS_COLORS[g.key]) : undefined;
      const useColors = colors?.every((color) => !!color) ?? false;
      return {
        chartType: content.type === 'pie' ? 'doughnut' : 'progress',
        labels,
        series: [
          {
            label: texts.issues,
            data: groups.map((group) => group.count),
            colors: useColors ? (colors as string[]) : undefined,
          },
        ],
        table: {
          headers: [texts.group, texts.issues],
          rows: groups.map((group, index) => [labels[index], group.count]),
        },
        isEmpty: data.total === 0,
        emptyText: texts.noIssues,
        emptyDescription: texts.noIssuesDescription,
      };
    }
    case 'created_vs_resolved': {
      const series = content.data.series;
      const labels = series.map((point) => formatShortDay(point.date, format));
      return {
        chartType: 'line',
        labels,
        series: [
          { label: texts.created, data: series.map((point) => point.created) },
          { label: texts.resolved, data: series.map((point) => point.resolved) },
        ],
        table: {
          headers: [texts.day, texts.created, texts.resolved],
          rows: series.map((point, index) => [labels[index], point.created, point.resolved]),
        },
        isEmpty: content.data.totalCreated === 0 && content.data.totalResolved === 0,
        emptyText: texts.noActivity,
        emptyDescription: texts.noActivityDescription,
      };
    }
    case 'sprint_burndown': {
      const points = content.data.points;
      const labels = points.map((point) => formatShortDay(point.date, format));
      return {
        chartType: 'line',
        labels,
        series: [
          {
            label: texts.pending,
            data: points.map((point) => point.remaining ?? Number.NaN),
          },
          { label: texts.ideal, data: points.map((point) => point.ideal), dashed: true },
        ],
        table: {
          headers: [texts.day, texts.pending, texts.ideal],
          rows: points.map((point, index) => [
            labels[index],
            point.remaining ?? '-',
            Math.round(point.ideal * 10) / 10,
          ]),
        },
        isEmpty: content.data.sprint === null || points.length === 0,
        emptyText: texts.noSprint,
        emptyDescription: texts.noSprintDescription,
      };
    }
    default:
      return null;
  }
}
