-- A passage on the screen that is not in the service.
--
-- The pastor asks for a verse nobody planned. The operator sends it up from
-- the Bible without adding it to the running order, and the screen goes back
-- to the service when it comes down. Carried opaquely, like the waiting
-- screen: the server has no opinion about what a slide says.
alter table presentation_state
    add column if not exists loose_verse jsonb;
