-- =============================================================
-- NDHU Student Hub — Course Prerequisites (CURATED)
-- =============================================================
-- NOT an official NDHU prerequisite list: data/ndhu_curricula.json has no
-- prerequisite information. These pairs are only the ones evident from the
-- curriculum itself:
--   * numbered sequences within a department (X I → X II)
--   * the CSIE programming chain: Programming I → II → Data Structures
--     → Algorithm Design and Analysis
-- Verify against the official course rules before relying on them.
--
-- Run AFTER schema.sql and seed.sql. Pairs are written as course codes and
-- resolved to course_id; an unknown code would silently drop a pair, so the
-- API tests assert the exact count (17).
-- =============================================================

INSERT INTO course_prerequisite (course_id, prereq_course_id)
SELECT c.course_id, p.course_id
FROM (VALUES
    -- CSIE
    ('MATH_102',  'MATH_101'),   -- Calculus II            ← Calculus I
    ('PHYS_102',  'PHYS_101'),   -- General Physics II     ← General Physics I
    ('PHYS_102L', 'PHYS_101L'),  -- General Physics Lab II ← Lab I
    ('CSIE_102',  'CSIE_101'),   -- Programming II         ← Programming I
    ('CSIE_202',  'CSIE_102'),   -- Data Structures        ← Programming II
    ('CSIE_203',  'CSIE_202'),   -- Algorithms             ← Data Structures
    ('CSIE_402',  'CSIE_401'),   -- Undergraduate Project II ← Project I

    -- FIN
    ('MGMT_103',  'MGMT_101'),   -- Calculus II            ← Calculus I
    ('ACCT_102',  'ACCT_101'),   -- Principles of Accounting II ← I
    ('STAT_202',  'STAT_201'),   -- Statistics II          ← Statistics I
    ('FIN_E204',  'FIN_201'),    -- Financial Mathematics II ← I
    ('FIN_E110',  'FIN_203'),    -- Econometrics II        ← Econometrics I
    ('FIN_E105',  'FIN_E104'),   -- Intermediate Accounting (II) ← (I)

    -- BM
    ('BM_107',    'BM_103'),     -- Principles of Accounting II ← I
    ('BM_E111',   'BM_106'),     -- Statistics II (S&M track)    ← Statistics I
    ('BM_E201',   'BM_106')      -- Statistics II (Supply Chain) ← Statistics I
) AS v(course_code, prereq_code)
JOIN course c ON c.course_code = v.course_code
JOIN course p ON p.course_code = v.prereq_code;
