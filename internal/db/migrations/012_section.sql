-- A moment in the service: "Alabanza", "Prédica", "Anuncios".
--
-- It is an item in the same ordered list as everything else, not a folder that
-- holds them. Whatever follows it belongs to it until the next one, so moving
-- an item into a moment is just moving it, and a service without any of these
-- reads exactly as it did before.
alter table collection_items drop constraint if exists collection_items_item_type_check;

alter table collection_items add constraint collection_items_item_type_check check (
    item_type in (
        'song', 'bible_verse', 'sermon', 'free_slide',
        'image_slide', 'video_slide', 'announcement', 'section'
    )
);
