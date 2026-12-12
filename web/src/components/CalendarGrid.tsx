import type { CalendarItem } from "../types";
type Day = { key: string; day: number; isCurrentMonth: boolean };
interface Props {
 days: Day[]; events: CalendarItem[];
 calendarPicking: boolean; customPicking: boolean; startDatePicking: boolean; customDateSet: Set<string>;
 isPastDate: (key: string) => boolean; isHoveredStartPattern: (day: Day) => boolean; isSelectedStartPattern: (day: Day) => boolean;
 pickingRepeat: string; selectionOutlinePath: string; onBeginSelection: (key: string, event: React.PointerEvent) => void;
 onContinueSelection: (key: string, disabled: boolean) => void; onKeyboardSelection: (key: string, event: React.KeyboardEvent) => void;
 onOpenDay: (key: string) => void; onOpenEvent: (item: CalendarItem) => void; onPointerLeave: () => void;
}
import { useLayoutEffect, useRef, useState } from "react";
import { occursOnDay } from "../lib/timeline";
import { TODAY_KEY, WEEKDAYS, calendarNote } from "../lib/calendar";

export default function CalendarGrid({
  days,
  events,
  calendarPicking,
  customPicking,
  startDatePicking,
  customDateSet,
  isPastDate,
  isHoveredStartPattern,
  isSelectedStartPattern,
  pickingRepeat,
  selectionOutlinePath,
  onBeginSelection,
  onContinueSelection,
  onKeyboardSelection,
  onOpenDay,
  onOpenEvent,
  onPointerLeave,
}: Props) {
  const grid = useRef<HTMLDivElement>(null);
  const [size, setSize] = useState({width: 100, height: 80});
  useLayoutEffect(() => {
    if (!grid.current) return;
    const observer = new ResizeObserver(([entry]) => setSize({width: entry.contentRect.width / 7, height: entry.contentRect.height / 6}));
    observer.observe(grid.current);
    return () => observer.disconnect();
  }, []);
  return (
    <>
      <div className="weekday-row" role="row">
        {WEEKDAYS.map((weekday) => (
          <div role="columnheader" key={weekday}>{weekday}</div>
        ))}
      </div>

      <div ref={grid} className="month-grid" role="grid" onPointerLeave={onPointerLeave}>
        {selectionOutlinePath && (
          <svg className="selection-outline" viewBox="0 0 7 6" preserveAspectRatio="none" aria-hidden="true">
            <path d={selectionOutlinePath} vectorEffect="non-scaling-stroke" />
          </svg>
        )}

        {days.map((day) => {
          const dayEvents = events
            .filter((item) => occursOnDay(item, day.key))
            .sort((left, right) => left.time.localeCompare(right.time));
          const selectedCustomDate = customDateSet.has(day.key);
          const pastDateDisabled = calendarPicking && isPastDate(day.key);
          const hoveredStartPattern = isHoveredStartPattern(day);
          const selectedStartPattern = isSelectedStartPattern(day);
          const selectedStartDate = !["每周", "每月"].includes(pickingRepeat) && selectedStartPattern;
          const selectedRepeatPattern = ["每周", "每月"].includes(pickingRepeat) && selectedStartPattern;

          return (
            <div
              className={[
                "day-cell",
                day.isCurrentMonth ? "" : "is-adjacent",
                day.key === TODAY_KEY ? "is-today" : "",
                selectedCustomDate ? "is-custom-selected" : "",
                hoveredStartPattern ? "is-start-highlighted" : "",
                selectedStartDate ? "is-start-selected" : "",
                selectedRepeatPattern ? "is-pattern-selected" : "",
                calendarPicking && !pastDateDisabled ? "is-pickable" : "",
                pastDateDisabled ? "is-past-disabled" : "",
              ].filter(Boolean).join(" ")}
              role="gridcell"
              key={day.key}
              onPointerDown={(event) => onBeginSelection(day.key, event)}
              onPointerEnter={() => onContinueSelection(day.key, pastDateDisabled)}
              onPointerMove={() => onContinueSelection(day.key, pastDateDisabled)}
            >
              <button
                className="date-button" title={`${day.key} ${calendarNote(day.key)}`}
                type="button"
                disabled={pastDateDisabled}
                aria-label={pastDateDisabled
                  ? `${day.key}已过期，不可选择`
                  : customPicking
                    ? `${selectedCustomDate ? "取消" : "选择"}${day.key}`
                    : startDatePicking
                      ? `选择开始日期${day.key}`
                      : `查看${day.key}日程`}
                aria-pressed={calendarPicking ? (customPicking ? selectedCustomDate : selectedStartPattern) : undefined}
                onKeyDown={(event) => onKeyboardSelection(day.key, event)}
                onClick={() => {
                  if (!calendarPicking) onOpenDay(day.key);
                }}
              >
                <span className="date-mark"><strong>{day.day}</strong></span>
                <small className="date-note">{calendarNote(day.key)}</small>
              </button>

              <MonthCellItems items={dayEvents} date={day.key} size={size} picking={calendarPicking} onOpen={onOpenEvent} onMore={() => onOpenDay(day.key)} />
            </div>
          );
        })}
      </div>
    </>
  );
}

function MonthCellItems({ items, date, size, picking, onOpen, onMore }: {
 items: CalendarItem[]; date: string; size: {width: number; height: number}; picking: boolean;
 onOpen: (item: CalendarItem) => void; onMore: () => void;
}) {

  const rows = Math.max(1, Math.floor((size.height - 28) / 21));
  const shown = items.length > rows ? rows - 1 : items.length;
  return <div className="month-chips" inert={picking} aria-hidden={picking || undefined}>
    {items.slice(0, shown).map(item => {
      const time = item.date < date ? "跨日" : item.time;
      const label = time + " " + item.title;
      return <button key={item.id} type="button"
        className={"month-chip" + (item.occurrenceDone ? " is-done" : "")}
        data-search-key={item.kind + "-" + (item.eventId || item.todoId)}
        style={{"--event-color":item.color}}
        title={label} aria-label={(item.kind === "todo" ? "待办 " : "日程 ") + label}
        onClick={() => onOpen(item)}>{label}</button>;
    })}
    {shown < items.length && <button className="chip-more" onClick={onMore}
      aria-label={date + "查看全部安排"}>+{items.length - shown} 更多</button>}
  </div>;
}
