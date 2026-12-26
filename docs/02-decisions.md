# 🧠 2. Decisions

Claude made these decisions while building. They are written down so that somebody can disagree with them.

| Decision | Alternative | Why | The price | When to think again |
|---|---|---|---|---|
| **Word rules guess how hard a question is** | ask a model to sort the questions | takes no time, costs nothing, and the reason can be shown to the student | wrong for some questions. The check catches part of that | when the measurement shows many hard questions starting small |
| **An error moves sideways, a rejected answer moves up** | always try the next model in the list | a timeout says nothing about ability, a bad quote does | a second small model never gets the chance to do it better | when two small models are good at different things |
| **Check the quote, not the meaning** | let a second model judge the answer | exact, fast, and the same result every time | a real quote can stand next to a wrong conclusion | when such cases show up in the evaluation |
| **"Not in the notes" needs the last model in line** | believe the small model | small models give up too early | questions without an answer take longer | when the small model gets this right often enough |
| **Price and waiting time in one number** | fixed order | works for free local models and for paid ones | 0.02 cents for a second is a guess, not a measurement | when somebody knows what a second is worth to a student |
| **FSRS for the dates, from a library** | the older SM-2, or own code | a published method with tests | one more dependency | |
| **Cards never start at the small model** | let it try first | it failed for most notes, and the student waited for nothing | the router saves nothing on cards | when a better small model is used |
| **PostgreSQL, SQL written by hand** | a database layer that writes the SQL | every rule about ownership can be read in one file | more typing | when there are many more tables |
| **The answer arrives in one piece** | show it word by word | it has to be checked before anybody sees it | the student waits and looks at a counter | |
| **The quiz does not change the dates** | count it like a review | recognising an answer is easier than remembering it | the student may expect it to count | when students ask for it |

## In my own words

*Open. I pick one decision and write down what I would have done, why, and what would change my mind.*
