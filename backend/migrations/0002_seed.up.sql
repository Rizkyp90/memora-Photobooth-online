INSERT INTO categories (kind, slug, name, sort_order) VALUES
('template','pink','Pink',1),('template','vintage','Vintage',2),('template','retro','Retro',3),
('template','minimal','Minimal',4),('template','scrapbook','Scrapbook',5),('template','cute','Cute',6),
('template','seasonal','Seasonal',7),('template','special-occasions','Special occasions',8),
('sticker','hearts','Hearts',1),('sticker','stars','Stars',2),('sticker','flowers','Flowers',3),
('sticker','bows','Bows',4),('sticker','cute-animals','Cute animals',5),('sticker','food','Food',6),
('sticker','doodles','Doodles',7),('sticker','seasonal','Seasonal',8),('sticker','text-decorations','Text decorations',9),
('backdrop','pastel','Pastel',1),('backdrop','gingham','Gingham',2),('backdrop','paper','Paper',3),
('backdrop','sky','Sky',4),('backdrop','floral','Floral',5),
('font','rounded','Rounded',1),('font','handwritten','Handwritten',2),('font','sans','Sans serif',3),('font','serif','Serif',4),
('frame','strip','Photo strip',1),('frame','grid','Grid',2),('frame','polaroid','Polaroid',3);

INSERT INTO filters (slug, title, params, default_intensity, sort_order) VALUES
('vintage','Vintage','{"brightness":-0.03,"contrast":0.1,"saturation":-0.2,"sepia":0.35}',100,1),
('warm','Warm','{"brightness":0.03,"contrast":0.05,"saturation":0.1,"hue":12}',100,2),
('cool','Cool','{"brightness":0,"contrast":0.05,"saturation":-0.05,"hue":-14}',100,3),
('retro','Retro','{"brightness":0.02,"contrast":0.2,"saturation":0.15,"sepia":0.2}',100,4),
('black-and-white','Black and white','{"brightness":0,"contrast":0.15,"saturation":-1}',100,5),
('soft-pink','Soft pink','{"brightness":0.06,"contrast":-0.05,"saturation":0.05,"tint":"#F8C9D8"}',100,6),
('film','Film','{"brightness":-0.02,"contrast":0.12,"saturation":-0.1,"grain":0.25}',100,7),
('fade','Fade','{"brightness":0.08,"contrast":-0.15,"saturation":-0.15}',100,8),
('dreamy','Dreamy','{"brightness":0.08,"contrast":-0.1,"saturation":0.1,"blur":0.6}',100,9);
