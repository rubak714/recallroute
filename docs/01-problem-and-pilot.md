# 🧭 1. Problem and pilot

> [!NOTE]
> Claude drafted this page. The section "In my own words" is mine, and it is still open.

## The problem

A study app makes a promise with every flashcard: this is what your notes say. A language model can break that
promise with a sentence that sounds right. The student learns the mistake and does not notice it.

A larger model makes fewer mistakes, but it is slower and costs more. For "Which enzyme fixes CO2?" it is more
than a student needs.

**The question of this project:** can a small model do the easy part of the work, if a program checks every reply
and passes the bad ones on?

## Who would care

This is a fictional case. No school, company or student was involved.

| Who | What they want |
|---|---|
| A student | cards that are true, and an answer before the bus comes |
| A company behind a study app | a lower price for each question, without more wrong answers |

## How success is measured

| Measure | Target |
|---|---|
| Wrong answers shown to the student | not more than with the large model alone |
| Typical waiting time | shorter than with the large model alone |

The targets were written before the final measurement. The result is in the [evaluation](05-evaluation.md).

## A realistic small pilot

One course, thirty volunteers, four weeks. Half of the requests go through the router and half go straight to the
large model. Compare reported mistakes, waiting time and price for each student. Stop early if the router shows
more wrong answers.

## In my own words

*Open. Why this problem matters to me, and what I would call a success.*
