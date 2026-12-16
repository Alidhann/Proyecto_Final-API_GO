-- Datos iniciales de recetas. Se puede ejecutar varias veces sin duplicar filas.
INSERT INTO recetas (
    id, title, category, image, summary, health_score, servings, ready_in_minutes
)
VALUES
    (1, 'Huevos a la mexicana', 'desayuno', 'https://res.cloudinary.com/l7nasebo/image/upload/v1796714229/Huevos-a-la-Mexicana-.webp', 'Huevos con jitomate, cebolla y chile.', 72.50, 2, 15),
    (2, 'Avena cremosa con plátano', 'desayuno', 'https://res.cloudinary.com/l7nasebo/image/upload/v1796715466/avena-con-platano.webp', 'Avena caliente endulzada con plátano maduro.', 88.00, 1, 10),
    (3, 'Ensalada fresca de nopales', 'comida', 'https://res.cloudinary.com/l7nasebo/image/upload/v1796716211/receta-de-ensalada-de-nopales.webp', 'Nopales con jitomate, cebolla y queso fresco.', 91.00, 2, 25),
    (4, 'Tacos de pollo al limón', 'cena', 'https://res.cloudinary.com/l7nasebo/image/upload/v1796716550/tacos-de-pollo-receta.jpg', 'Tacos de pollo sazonados con limón y especias.', 79.00, 4, 30),
    (5, 'Sopa casera de verduras', 'comida', 'https://res.cloudinary.com/l7nasebo/image/upload/v1796716837/sopa-de-verduras-receta.webp', 'Caldo ligero con verduras de temporada.', 94.00, 4, 35),
    (6, 'Pasta al pesto de albahaca', 'comida', 'https://res.cloudinary.com/l7nasebo/image/upload/v1796717034/pasta-pesto-receta.jpg', 'Pasta con salsa de albahaca, ajo y queso.', 76.50, 3, 25),
    (7, 'Salmón al horno con limón', 'cena', 'https://res.cloudinary.com/l7nasebo/image/upload/v1796717221/salmon-al-horno-con-limon.jpg', 'Filetes de salmón horneados con limón y hierbas.', 89.00, 2, 28),
    (8, 'Guacamole con pico de gallo', 'snack', 'https://res.cloudinary.com/l7nasebo/image/upload/v1796717392/guacamole-con-pico-de-gallo.webp', 'Aguacate machacado con jitomate, cebolla y cilantro.', 86.00, 4, 12),
    (9, 'Arroz con leche y canela', 'postre', 'https://res.cloudinary.com/l7nasebo/image/upload/v1796717746/arroz-con-leche-canela.webp', 'Arroz cocido lentamente con leche y canela.', 58.00, 6, 45),
    (10, 'Hotcakes de avena y canela', 'desayuno', 'https://res.cloudinary.com/l7nasebo/image/upload/v1796718004/hot-cakes-con-avena.jpg', 'Hotcakes suaves preparados con avena y canela.', 81.00, 4, 22)
ON CONFLICT (id) DO NOTHING;

SELECT setval(
    pg_get_serial_sequence('recetas', 'id'),
    COALESCE(MAX(id), 1),
    MAX(id) IS NOT NULL
)
FROM recetas;

INSERT INTO receta_ingredientes (receta_id, posicion, original)
VALUES
    (1, 1, '4 huevos'),
    (1, 2, '2 jitomates'),
    (1, 3, '1/4 de cebolla'),
    (2, 1, '1/2 taza de avena'),
    (2, 2, '1 plátano'),
    (2, 3, '1 taza de leche'),
    (3, 1, '2 tazas de nopales cocidos'),
    (3, 2, '2 jitomates'),
    (3, 3, '50 g de queso fresco'),
    (4, 1, '400 g de pechuga de pollo'),
    (4, 2, '8 tortillas de maíz'),
    (4, 3, '2 limones'),
    (5, 1, '2 zanahorias'),
    (5, 2, '1 calabacita'),
    (5, 3, '1 litro de caldo de verduras'),
    (6, 1, '300 g de pasta'),
    (6, 2, '1 taza de hojas de albahaca'),
    (6, 3, '40 g de queso parmesano'),
    (7, 1, '2 filetes de salmón'),
    (7, 2, '1 limón'),
    (7, 3, '1 cucharada de aceite de oliva'),
    (8, 1, '2 aguacates maduros'),
    (8, 2, '1 jitomate'),
    (8, 3, '1/4 de cebolla'),
    (9, 1, '1 taza de arroz'),
    (9, 2, '1 litro de leche'),
    (9, 3, '1 rama de canela'),
    (10, 1, '1 taza de avena molida'),
    (10, 2, '1 huevo'),
    (10, 3, '1/2 cucharadita de canela')
ON CONFLICT (receta_id, posicion) DO NOTHING;

INSERT INTO receta_grupos_instrucciones (receta_id, grupo_numero)
VALUES (1, 1), (2, 1), (3, 1), (4, 1), (5, 1),
       (6, 1), (7, 1), (8, 1), (9, 1), (10, 1)
ON CONFLICT (receta_id, grupo_numero) DO NOTHING;

INSERT INTO receta_pasos (receta_id, grupo_numero, numero, step)
VALUES
    (1, 1, 1, 'Picar el jitomate y la cebolla.'),
    (1, 1, 2, 'Cocinar las verduras y agregar los huevos batidos.'),
    (2, 1, 1, 'Calentar la leche en una olla.'),
    (2, 1, 2, 'Agregar la avena y el plátano en rodajas; cocinar hasta espesar.'),
    (3, 1, 1, 'Cortar los nopales cocidos y el jitomate.'),
    (3, 1, 2, 'Mezclar con cebolla y queso fresco.'),
    (4, 1, 1, 'Cocinar el pollo y cortarlo en tiras.'),
    (4, 1, 2, 'Servir en tortillas calientes con jugo de limón.'),
    (5, 1, 1, 'Cortar las verduras en trozos pequeños.'),
    (5, 1, 2, 'Cocerlas en el caldo hasta que estén suaves.'),
    (6, 1, 1, 'Cocer la pasta siguiendo las instrucciones del paquete.'),
    (6, 1, 2, 'Mezclar con el pesto y el queso parmesano.'),
    (7, 1, 1, 'Colocar el salmón en una bandeja y añadir limón.'),
    (7, 1, 2, 'Hornear hasta que el pescado esté cocido.'),
    (8, 1, 1, 'Machacar los aguacates con un tenedor.'),
    (8, 1, 2, 'Incorporar jitomate y cebolla picados.'),
    (9, 1, 1, 'Cocer el arroz en agua hasta que esté suave.'),
    (9, 1, 2, 'Añadir leche y canela; cocinar a fuego bajo, moviendo.'),
    (10, 1, 1, 'Mezclar la avena molida con huevo y canela.'),
    (10, 1, 2, 'Cocinar porciones de la mezcla en una sartén caliente.')
ON CONFLICT (receta_id, grupo_numero, numero) DO NOTHING;

INSERT INTO recetas_similares (receta_id, similar_receta_id, posicion)
VALUES
    (1, 2, 1), (1, 10, 2),
    (2, 10, 1), (2, 1, 2),
    (3, 8, 1), (3, 5, 2),
    (4, 7, 1), (4, 6, 2),
    (5, 3, 1), (5, 8, 2),
    (6, 4, 1), (6, 7, 2),
    (7, 4, 1), (7, 6, 2),
    (8, 3, 1), (8, 5, 2),
    (9, 10, 1), (9, 2, 2),
    (10, 2, 1), (10, 9, 2)
ON CONFLICT DO NOTHING;
