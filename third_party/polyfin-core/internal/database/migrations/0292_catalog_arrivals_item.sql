-- The catalogs a title was seen in, read by title for the date added
-- listings and details tell (see library.Service.FirstSeen).
CREATE INDEX catalog_arrivals_item ON catalog_arrivals (item_id);
