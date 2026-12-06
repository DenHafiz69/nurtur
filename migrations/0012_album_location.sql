-- Optional location metadata for album photos (place name and/or GPS coordinates).

ALTER TABLE album_photos ADD COLUMN location_name TEXT NOT NULL DEFAULT '';
ALTER TABLE album_photos ADD COLUMN location_lat REAL;
ALTER TABLE album_photos ADD COLUMN location_lng REAL;
