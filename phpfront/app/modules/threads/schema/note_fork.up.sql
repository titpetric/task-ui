-- fork_of is the thread a message branched out of: the message named another
-- agent, and that agent answers in a thread of its own, linked back here.
ALTER TABLE note ADD COLUMN fork_of TEXT NOT NULL DEFAULT '';
