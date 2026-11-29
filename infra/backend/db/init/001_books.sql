CREATE TABLE IF NOT EXISTS books (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    author TEXT NOT NULL,
    published_year INT
);

INSERT INTO books (title, author, published_year) VALUES
    ('吾輩は猫である', '夏目漱石', 1905),
    ('人間失格', '太宰治', 1948),
    ('坊っちゃん', '夏目漱石', 1906),
    ('こころ', '夏目漱石', 1914),
    ('雪国', '川端康成', 1948),
    ('伊豆の踊子', '川端康成', 1926),
    ('羅生門', '芥川龍之介', 1915),
    ('蜘蛛の糸', '芥川龍之介', 1918),
    ('美しい村', '堀辰雄', 1934),
    ('斜陽', '太宰治', 1947),
    ('老人と海', 'アーネスト・ヘミングウェイ', 1952),
    ('1984年', 'ジョージ・オーウェル', 1949);
