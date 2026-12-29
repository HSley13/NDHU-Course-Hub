-- =============================================================
-- NDHU Student Hub — Seed Data
-- =============================================================
-- Run AFTER schema.sql to populate departments, programs, courses,
-- and community board categories.
-- Data sourced from official NDHU curriculum pages and collego.edu.tw
-- =============================================================

-- =====================
-- DEPARTMENTS
-- =====================
-- student_id_code: 系所代碼 from the 教務處 113學年度 code table
INSERT INTO department (department_id, name_en, name_zh, college_en, college_zh, student_id_code) VALUES
('CSIE', 'Computer Science and Information Engineering', '資訊工程學系', 'College of Science and Engineering', '理工學院', '21'),
('FIN',  'Finance', '財務金融學系', 'College of Management', '管理學院', '36'),
('BM',   'Business Management', '企業管理學系', 'College of Management', '管理學院', '32');

-- =====================
-- PROGRAMS — CSIE
-- =====================
-- Elective tracks by cohort (offered_from / offered_until = 民國 entry year):
-- the 112-113 curricula offer two tracks (choose one); from 114 the only
-- track is Information Technology and Intelligent Systems.
INSERT INTO program (program_id, department_id, name_en, name_zh, required_credits, program_type, offered_from, offered_until) VALUES
('CSIE_FUND',      'CSIE', 'Fundamental Program',                          '基礎學程',               23, 'required',       NULL, NULL),
('CSIE_CORE1',     'CSIE', 'Core Program (I)',                              '核心學程(一)',             0, 'required',       NULL, NULL),
('CSIE_CORE2',     'CSIE', 'Core Program (II)',                             '核心學程(二)',             0, 'required',       NULL, NULL),
('CSIE_ELEC_MIC',  'CSIE', 'Multimedia and Intelligent Computing',         '多媒體與智慧計算學程',     21, 'elective_track', NULL, 113),
('CSIE_ELEC_NS',   'CSIE', 'Network and System',                           '網路與系統學程',           21, 'elective_track', NULL, 113),
('CSIE_ELEC_ITIS', 'CSIE', 'Information Technology and Intelligent Systems', '資訊科技與智慧系統學程', 21, 'elective_track', 114,  NULL);

-- =====================
-- PROGRAMS — Finance
-- =====================
INSERT INTO program (program_id, department_id, name_en, name_zh, required_credits, program_type) VALUES
('FIN_MGMT_FOUND', 'FIN', 'College of Management Foundation Program', '管理學院基礎學程',       21, 'required'),
('FIN_CORE',       'FIN', 'Finance Department Core Program',          '財務金融學系核心學程',    27, 'required'),
('FIN_TRACK_FIN',  'FIN', 'Finance Track',                            '財務學程',                0, 'elective_track'),
('FIN_TRACK_BANK', 'FIN', 'Banking / Financial Institutions Track',   '金融學程',                0, 'elective_track');

-- =====================
-- PROGRAMS — Business Management
-- =====================
INSERT INTO program (program_id, department_id, name_en, name_zh, required_credits, program_type) VALUES
('BM_REQUIRED',   'BM', 'Required Courses',                   '必修課程',           0, 'required'),
('BM_TRACK_SM',   'BM', 'Strategy and Marketing Track',       '策略與行銷學程',      0, 'elective_track'),
('BM_TRACK_SCD',  'BM', 'Supply Chain and Distribution Track', '供應鏈與流通學程',    0, 'elective_track');

-- =====================
-- COURSES — CSIE Fundamental
-- =====================
INSERT INTO course (course_code, program_id, name_en, name_zh, credits, typical_year, typical_semester, required_in_track) VALUES
('MATH_101',  'CSIE_FUND', 'Calculus I',                              '微積分(一)',         3, 1, 1, TRUE),
('MATH_102',  'CSIE_FUND', 'Calculus II',                             '微積分(二)',         3, 1, 2, TRUE),
('PHYS_101',  'CSIE_FUND', 'General Physics I',                       '普通物理學(一)',     3, 1, 1, TRUE),
('PHYS_102',  'CSIE_FUND', 'General Physics II',                      '普通物理學(二)',     3, 1, 2, TRUE),
('PHYS_101L', 'CSIE_FUND', 'General Physics Lab I',                   '普通物理實驗(一)',   1, 1, 1, TRUE),
('PHYS_102L', 'CSIE_FUND', 'General Physics Lab II',                  '普通物理實驗(二)',   1, 1, 2, TRUE),
('CSIE_101',  'CSIE_FUND', 'Introduction to Computer Programming I',  '計算機程式設計(一)', 3, 1, 1, TRUE),
('MATH_201',  'CSIE_FUND', 'Linear Algebra',                          '線性代數',           3, 2, 1, TRUE),
('CSIE_100',  'CSIE_FUND', 'Introduction to Computer Science',        '計算機概論',         3, 1, 1, TRUE);

-- CSIE Core I
INSERT INTO course (course_code, program_id, name_en, name_zh, credits, typical_year, typical_semester, required_in_track) VALUES
('CSIE_102',  'CSIE_CORE1', 'Introduction to Computer Programming II',     '計算機程式設計(二)',       3, 1, 2, TRUE),
('CSIE_102L', 'CSIE_CORE1', 'Introduction to Computer Programming Lab II', '計算機程式設計實習(二)',   1, 1, 2, TRUE),
('CSIE_201',  'CSIE_CORE1', 'Digital Logic Design',                        '數位邏輯設計',             3, 2, 1, TRUE),
('CSIE_202',  'CSIE_CORE1', 'Data Structures',                             '資料結構',                 3, 2, 1, TRUE),
('CSIE_202L', 'CSIE_CORE1', 'Data Structures Lab',                         '資料結構實習',             1, 2, 1, TRUE),
('CSIE_203',  'CSIE_CORE1', 'Algorithm Design and Analysis',               '演算法設計與分析',         3, 2, 2, TRUE),
('CSIE_203L', 'CSIE_CORE1', 'Algorithm Design and Analysis Lab',           '演算法設計與分析實習',     1, 2, 2, TRUE),
('MATH_202',  'CSIE_CORE1', 'Discrete Mathematics',                        '離散數學',                 3, 2, 1, TRUE);

-- CSIE Core II
INSERT INTO course (course_code, program_id, name_en, name_zh, credits, typical_year, typical_semester, required_in_track) VALUES
('MATH_301', 'CSIE_CORE2', 'Probability',                            '機率論',             3, 3, 1, TRUE),
('CSIE_301', 'CSIE_CORE2', 'Computer Organization',                  '計算機組織',         3, 3, 1, TRUE),
('CSIE_302', 'CSIE_CORE2', 'Programming Languages and Compilers',    '程式語言與編譯器',   3, 3, 1, TRUE),
('CSIE_303', 'CSIE_CORE2', 'Computer Architecture',                  '計算機結構',         3, 3, 2, TRUE),
('CSIE_304', 'CSIE_CORE2', 'Formal Languages',                       '正規語言',           3, 3, 2, TRUE),
('CSIE_305', 'CSIE_CORE2', 'Operating Systems',                      '作業系統',           3, 3, 2, TRUE),
('CSIE_401', 'CSIE_CORE2', 'Undergraduate Project I',                '大學專題(一)',       1, 4, 1, TRUE),
('CSIE_402', 'CSIE_CORE2', 'Undergraduate Project II',               '大學專題(二)',       1, 4, 2, TRUE);

-- CSIE Elective: Multimedia and Intelligent Computing
INSERT INTO course (course_code, program_id, name_en, name_zh, credits, typical_year, typical_semester, required_in_track) VALUES
('CSIE_E101', 'CSIE_ELEC_MIC', 'Machine Learning',             '機器學習',       3, 3, 1, FALSE),
('CSIE_E102', 'CSIE_ELEC_MIC', 'Deep Learning',                '深度學習',       3, 3, 2, FALSE),
('CSIE_E103', 'CSIE_ELEC_MIC', 'Computer Vision',              '電腦視覺',       3, 3, 2, FALSE),
('CSIE_E104', 'CSIE_ELEC_MIC', 'Artificial Intelligence',      '人工智慧',       3, 3, 1, FALSE),
('CSIE_E105', 'CSIE_ELEC_MIC', 'Data Mining',                  '資料探勘',       3, 3, 2, FALSE),
('CSIE_E106', 'CSIE_ELEC_MIC', 'Natural Language Processing',  '自然語言處理',   3, 4, 1, FALSE),
('CSIE_E107', 'CSIE_ELEC_MIC', 'Pattern Recognition',          '圖型識別',       3, 3, 2, FALSE),
('CSIE_E108', 'CSIE_ELEC_MIC', 'Image Processing',             '影像處理',       3, 3, 1, FALSE),
('CSIE_E109', 'CSIE_ELEC_MIC', 'Multimedia Systems',           '多媒體系統',     3, 3, 2, FALSE),
('CSIE_E110', 'CSIE_ELEC_MIC', 'Information Retrieval',        '資訊檢索',       3, 4, 1, FALSE),
('CSIE_E111', 'CSIE_ELEC_MIC', 'Neural Networks',              '類神經網路',     3, 3, 2, FALSE),
('CSIE_E112', 'CSIE_ELEC_MIC', 'Computer Graphics',            '電腦圖學',       3, 3, 1, FALSE),
('CSIE_E113', 'CSIE_ELEC_MIC', 'Digital Signal Processing',    '數位訊號處理',   3, 3, 2, FALSE),
('CSIE_E114', 'CSIE_ELEC_MIC', 'Reinforcement Learning',       '強化學習',       3, 4, 1, FALSE),
('CSIE_E115', 'CSIE_ELEC_MIC', 'Big Data Analytics',           '巨量資料分析',   3, 4, 1, FALSE);

-- CSIE Elective: Network and System
INSERT INTO course (course_code, program_id, name_en, name_zh, credits, typical_year, typical_semester, required_in_track) VALUES
('CSIE_E201', 'CSIE_ELEC_NS', 'Computer Networks',                '計算機網路',         3, 3, 1, FALSE),
('CSIE_E202', 'CSIE_ELEC_NS', 'Information Security',             '資訊安全',           3, 3, 2, FALSE),
('CSIE_E203', 'CSIE_ELEC_NS', 'Cloud Computing',                  '雲端計算',           3, 4, 1, FALSE),
('CSIE_E204', 'CSIE_ELEC_NS', 'Database Systems',                 '資料庫系統',         3, 3, 1, FALSE),
('CSIE_E205', 'CSIE_ELEC_NS', 'Software Engineering',             '軟體工程',           3, 3, 2, FALSE),
('CSIE_E206', 'CSIE_ELEC_NS', 'Distributed Systems',              '分散式系統',         3, 4, 1, FALSE),
('CSIE_E207', 'CSIE_ELEC_NS', 'Embedded Systems',                 '嵌入式系統',         3, 3, 2, FALSE),
('CSIE_E208', 'CSIE_ELEC_NS', 'Internet of Things',               '物聯網',             3, 4, 1, FALSE),
('CSIE_E209', 'CSIE_ELEC_NS', 'Parallel Computing',               '平行計算',           3, 4, 1, FALSE),
('CSIE_E210', 'CSIE_ELEC_NS', 'Web Programming',                  '網頁程式設計',       3, 2, 2, FALSE),
('CSIE_E211', 'CSIE_ELEC_NS', 'System Administration',            '系統管理',           3, 3, 1, FALSE),
('CSIE_E212', 'CSIE_ELEC_NS', 'Mobile Application Development',   '行動應用程式開發',   3, 3, 2, FALSE),
('CSIE_E213', 'CSIE_ELEC_NS', 'Network Security',                 '網路安全',           3, 4, 1, FALSE),
('CSIE_E214', 'CSIE_ELEC_NS', 'Wireless Networks',                '無線網路',           3, 4, 1, FALSE),
('CSIE_E215', 'CSIE_ELEC_NS', 'Cryptography',                     '密碼學',             3, 4, 2, FALSE);

-- CSIE Elective Track — Information Technology and Intelligent Systems
-- (114 curriculum on; 課規查詢 114 學年度資訊科技與智慧系統學程, 21 credits,
-- every course elective, all 3 credits). Course numbers are this app's own;
-- the official numbers are CSIE21400 … MS__41200 in the same order. Several
-- share an English name with an older track's course (e.g. Database
-- Systems), so course_equivalence counts them as the same course.
INSERT INTO course (course_code, program_id, name_en, name_zh, credits, typical_year, typical_semester, required_in_track) VALUES
('CSIE_I101', 'CSIE_ELEC_ITIS', 'Introduction to Bioinformatics', '生物資訊學導論', 3, 3, 1, FALSE),
('CSIE_I102', 'CSIE_ELEC_ITIS', 'Database Systems', '資料庫系統', 3, 4, 2, FALSE),
('CSIE_I103', 'CSIE_ELEC_ITIS', 'Introduction to Image Processing', '影像處理導論', 3, 3, 1, FALSE),
('CSIE_I104', 'CSIE_ELEC_ITIS', 'Software Engineering', '軟體工程', 3, 3, 2, FALSE),
('CSIE_I105', 'CSIE_ELEC_ITIS', 'Information Security', '資訊安全', 3, 3, 2, FALSE),
('CSIE_I106', 'CSIE_ELEC_ITIS', 'System Programming', '系統程式', 3, 3, 2, FALSE),
('CSIE_I107', 'CSIE_ELEC_ITIS', 'Computer Vision', '電腦視覺', 3, 3, 1, FALSE),
('CSIE_I108', 'CSIE_ELEC_ITIS', 'Graph Theory', '圖形理論', 3, 4, 2, FALSE),
('CSIE_I109', 'CSIE_ELEC_ITIS', 'Network Programming Design', '網路程式設計', 3, 3, 2, FALSE),
('CSIE_I110', 'CSIE_ELEC_ITIS', 'Internet Protocols', '網際網路通訊協定', 3, 4, 1, FALSE),
('CSIE_I111', 'CSIE_ELEC_ITIS', 'Wireless Networks', '無線網路', 3, 4, 2, FALSE),
('CSIE_I112', 'CSIE_ELEC_ITIS', 'Computer Networks', '計算機網路', 3, 3, 2, FALSE),
('CSIE_I113', 'CSIE_ELEC_ITIS', 'Introduction to Digital Signal Processing', '數位訊號處理導論', 3, 3, 1, FALSE),
('CSIE_I114', 'CSIE_ELEC_ITIS', 'Introduction to Virtual Reality', '虛擬實境導論', 3, 3, 2, FALSE),
('CSIE_I115', 'CSIE_ELEC_ITIS', 'Introduction to Soft Computing', '柔性計算導論', 3, 3, 2, FALSE),
('CSIE_I116', 'CSIE_ELEC_ITIS', 'Introduction to Embedded System Design', '嵌入式系統設計概論', 3, 3, 2, FALSE),
('CSIE_I117', 'CSIE_ELEC_ITIS', 'XML Design and Applications', 'XML設計與應用', 3, 3, 2, FALSE),
('CSIE_I118', 'CSIE_ELEC_ITIS', 'Introductory Machine Learning', '機器學習導論', 3, 3, 1, FALSE),
('CSIE_I119', 'CSIE_ELEC_ITIS', 'Introduction to Big Data Analytics', '大數據分析導論', 3, 3, 1, FALSE),
('CSIE_I120', 'CSIE_ELEC_ITIS', 'Introductory Deep Learning', '深度學習導論', 3, 3, 1, FALSE),
('CSIE_I121', 'CSIE_ELEC_ITIS', 'Introduction to Data Science', '資料科學導論', 3, 3, 2, FALSE),
('CSIE_I122', 'CSIE_ELEC_ITIS', 'Introduction to Generative AI', '生成式AI導論', 3, 4, 1, FALSE),
('CSIE_I123', 'CSIE_ELEC_ITIS', 'Scalable Computing: Foundation and Practice', '可擴展運算基礎與實務', 3, 4, 2, FALSE),
('CSIE_I124', 'CSIE_ELEC_ITIS', 'Programming Multimedia APPs for Mobile Platforms', '行動裝置多媒體應用程式設計實作', 3, 3, 1, FALSE),
('CSIE_I125', 'CSIE_ELEC_ITIS', 'Smart Mobile Application Design', '智慧行動應用設計', 3, 4, 1, FALSE),
('CSIE_I126', 'CSIE_ELEC_ITIS', 'Foundation and Practice of Deep Learning', '深度學習基石與實務', 3, 4, 2, FALSE),
('CSIE_I127', 'CSIE_ELEC_ITIS', 'Artificial Intelligence', '人工智慧', 3, 4, 1, FALSE),
('CSIE_I128', 'CSIE_ELEC_ITIS', 'Image Processing', '影像處理', 3, 4, 1, FALSE),
('CSIE_I129', 'CSIE_ELEC_ITIS', 'Distributed Systems', '分散式系統', 3, 4, 2, FALSE),
('CSIE_I130', 'CSIE_ELEC_ITIS', 'Computer Networks and Communications', '電腦網路與通訊', 3, 4, 1, FALSE),
('CSIE_I131', 'CSIE_ELEC_ITIS', 'Next Generation Internets', '下一代網際網路', 3, 4, 2, FALSE),
('CSIE_I132', 'CSIE_ELEC_ITIS', 'Advanced Algorithms', '高等演算法', 3, 4, 1, FALSE),
('CSIE_I133', 'CSIE_ELEC_ITIS', 'Advanced Graph Theory', '高等圖形理論', 3, 4, 2, FALSE),
('CSIE_I134', 'CSIE_ELEC_ITIS', 'Pattern Recognition', '圖型識別', 3, 4, 1, FALSE),
('CSIE_I135', 'CSIE_ELEC_ITIS', 'Very Large Integrated Circuit Design', '超大型積體電路設計', 3, 4, 2, FALSE),
('CSIE_I136', 'CSIE_ELEC_ITIS', 'Intelligent System Design', '智慧型系統設計', 3, 4, 2, FALSE),
('CSIE_I137', 'CSIE_ELEC_ITIS', 'Advanced Information Retrieval', '高等資訊檢索', 3, 4, 1, FALSE),
('CSIE_I138', 'CSIE_ELEC_ITIS', 'Wireless Internet', '無線網際網路', 3, 4, 1, FALSE),
('CSIE_I139', 'CSIE_ELEC_ITIS', 'Data Mining', '資料探勘', 3, 4, 1, FALSE),
('CSIE_I140', 'CSIE_ELEC_ITIS', 'Project Management', '專案管理', 3, 4, 2, FALSE),
('CSIE_I141', 'CSIE_ELEC_ITIS', 'Big Data Systems', '大數據系統', 3, 4, 2, FALSE),
('CSIE_I142', 'CSIE_ELEC_ITIS', 'Optimization Methods and Applications', '最佳化方法與應用', 3, 4, 2, FALSE),
('CSIE_I143', 'CSIE_ELEC_ITIS', 'Machine Learning', '機器學習', 3, 4, 2, FALSE),
('CSIE_I144', 'CSIE_ELEC_ITIS', 'Blockchain Principle and Application', '區塊鏈原理與應用', 3, 4, 2, FALSE),
('CSIE_I145', 'CSIE_ELEC_ITIS', 'Recommender System', '推薦系統', 3, 4, 2, FALSE),
('CSIE_I146', 'CSIE_ELEC_ITIS', 'Information Security Management System', '資訊安全管理系統', 3, 4, 1, FALSE),
('CSIE_I147', 'CSIE_ELEC_ITIS', 'Realization of Soft Computing Systems', '柔性計算系統實務', 3, 4, 1, FALSE),
('CSIE_I148', 'CSIE_ELEC_ITIS', 'Intelligent IoT Technologies and Applications', '智慧物聯網技術與應用', 3, 4, 2, FALSE),
('CSIE_I149', 'CSIE_ELEC_ITIS', 'Unmanned Aerial Vehicle in Mobile Networks', '行動網路之無人載具系統與應用', 3, 4, 2, FALSE),
('CSIE_I150', 'CSIE_ELEC_ITIS', 'Theory of Computer Games', '電腦對局理論', 3, 4, 1, FALSE),
('CSIE_I151', 'CSIE_ELEC_ITIS', 'Machine Learning in Computer Vision', '電腦視覺與機器學習', 3, 4, 2, FALSE),
('CSIE_I152', 'CSIE_ELEC_ITIS', 'Clinical Medicine and Smart Healthcare', '臨床醫學與智慧醫療照護', 3, 4, 1, FALSE),
('CSIE_I153', 'CSIE_ELEC_ITIS', 'Mobile Payment Applications and Implementations', '數位支付應用與實務', 3, 3, 2, FALSE),
('CSIE_I154', 'CSIE_ELEC_ITIS', 'Field Practice', '企業實習', 3, 4, 2, FALSE),
('CSIE_I155', 'CSIE_ELEC_ITIS', 'The Basic Certification Course for IC Substrate Process', 'IC載板製程基礎認證課程', 3, 4, 2, FALSE);

-- =====================
-- COURSES — Finance: Management Foundation
-- =====================
INSERT INTO course (course_code, program_id, name_en, name_zh, credits, typical_year, typical_semester, required_in_track) VALUES
('MGMT_101', 'FIN_MGMT_FOUND', 'Calculus I',                               '微積分(一)',         3, 1, 1, TRUE),
('ECON_101', 'FIN_MGMT_FOUND', 'Principles of Economics - Microeconomics', '經濟學原理-個體篇',  3, 1, 1, TRUE),
('ACCT_101', 'FIN_MGMT_FOUND', 'Principles of Accounting I',               '會計學原理(一)',     3, 1, 1, TRUE),
('MGMT_100', 'FIN_MGMT_FOUND', 'Management',                               '管理學',             3, 1, 2, TRUE),
('MGMT_102', 'FIN_MGMT_FOUND', 'Business English',                         '商用英文',           3, 1, 2, TRUE),
('STAT_201', 'FIN_MGMT_FOUND', 'Statistics I',                              '統計學(一)',         3, 2, 1, TRUE),
('LAW_201',  'FIN_MGMT_FOUND', 'Business Law',                              '商事法',             3, 2, 1, TRUE);

-- Finance Core
INSERT INTO course (course_code, program_id, name_en, name_zh, credits, typical_year, typical_semester, required_in_track) VALUES
('MGMT_103', 'FIN_CORE', 'Calculus II',                        '微積分(二)',         3, 1, 2, TRUE),
('ECON_102', 'FIN_CORE', 'Principles of Economics - Macroeconomics', '經濟學原理-總體篇', 3, 1, 2, TRUE),
('ACCT_102', 'FIN_CORE', 'Principles of Accounting II',        '會計學原理(二)',     3, 1, 2, TRUE),
('FIN_201',  'FIN_CORE', 'Financial Mathematics I',             '財務數學(一)',       3, 2, 1, TRUE),
('STAT_202', 'FIN_CORE', 'Statistics II',                       '統計學(二)',         3, 2, 2, TRUE),
('FIN_202',  'FIN_CORE', 'Financial Software Applications',     '財務軟體應用',       3, 2, 2, TRUE),
('FIN_203',  'FIN_CORE', 'Econometrics I',                      '計量經濟學(一)',     3, 3, 1, TRUE),
('FIN_204',  'FIN_CORE', 'Investments',                         '投資學',             3, 2, 2, TRUE),
('FIN_205',  'FIN_CORE', 'Financial Management',                '財務管理',           3, 2, 2, TRUE);

-- Finance Track
INSERT INTO course (course_code, program_id, name_en, name_zh, credits, typical_year, typical_semester, required_in_track) VALUES
('FIN_E101', 'FIN_TRACK_FIN', 'Intermediate Financial Management', '中級財務管理',     3, 2, 2, TRUE),
('FIN_E102', 'FIN_TRACK_FIN', 'Derivatives',                       '衍生性金融商品',   3, 3, 1, TRUE),
('FIN_E103', 'FIN_TRACK_FIN', 'Financial Case Studies',            '財務個案',         3, 4, 1, TRUE),
('FIN_E104', 'FIN_TRACK_FIN', 'Intermediate Accounting (I)',       '中級會計學(上)',   4, 2, 1, FALSE),
('FIN_E105', 'FIN_TRACK_FIN', 'Intermediate Accounting (II)',      '中級會計學(下)',   4, 2, 2, FALSE),
('FIN_E106', 'FIN_TRACK_FIN', 'Money and Banking',                 '貨幣銀行學',       3, 3, 1, TRUE),
('FIN_E107', 'FIN_TRACK_FIN', 'Financial Statement Analysis',      '財務報表分析',     3, 3, 1, FALSE),
('FIN_E108', 'FIN_TRACK_FIN', 'International Financial Management','國際財務管理',     3, 3, 2, FALSE),
('FIN_E109', 'FIN_TRACK_FIN', 'Portfolio Theory',                  '投資組合理論',     3, 3, 2, FALSE),
('FIN_E110', 'FIN_TRACK_FIN', 'Econometrics II',                   '計量經濟學(二)',   3, 3, 2, FALSE),
('FIN_E111', 'FIN_TRACK_FIN', 'Financial English',                 '財經英文',         3, 3, 1, TRUE),
('FIN_E112', 'FIN_TRACK_FIN', 'Finance Practice Seminar',          '財金實務講座',     1, 3, 2, FALSE),
('FIN_E113', 'FIN_TRACK_FIN', 'Behavioral Finance',                '行為財務學',       3, 4, 1, TRUE),
('FIN_E114', 'FIN_TRACK_FIN', 'Corporate Internship',              '企業實習',         2, 4, 1, FALSE);

-- Banking Track
INSERT INTO course (course_code, program_id, name_en, name_zh, credits, typical_year, typical_semester, required_in_track) VALUES
('FIN_E201', 'FIN_TRACK_BANK', 'Money and Banking',                '貨幣銀行學',       3, 3, 1, TRUE),
('FIN_E202', 'FIN_TRACK_BANK', 'Derivatives',                      '衍生性金融商品',   3, 3, 1, TRUE),
('FIN_E203', 'FIN_TRACK_BANK', 'Financial Institutions and Markets','金融機構與市場',   3, 4, 1, TRUE),
('FIN_E204', 'FIN_TRACK_BANK', 'Financial Mathematics II',         '財務數學(二)',     3, 2, 2, FALSE),
('FIN_E205', 'FIN_TRACK_BANK', 'Financial Practice',               '金融實務',         3, 3, 2, FALSE),
('FIN_E206', 'FIN_TRACK_BANK', 'Mathematical Statistics I',        '數理統計學(一)',   3, 3, 1, TRUE),
('FIN_E207', 'FIN_TRACK_BANK', 'Fund Management',                  '基金管理',         3, 3, 2, FALSE),
('FIN_E208', 'FIN_TRACK_BANK', 'Risk Management',                  '風險管理',         3, 3, 2, FALSE),
('FIN_E209', 'FIN_TRACK_BANK', 'International Financial Markets',  '國際金融市場',     3, 3, 2, TRUE),
('FIN_E210', 'FIN_TRACK_BANK', 'Fixed Income Securities',          '固定收益證券',     3, 4, 1, FALSE);

-- =====================
-- COURSES — Business Management: Required
-- =====================
INSERT INTO course (course_code, program_id, name_en, name_zh, credits, typical_year, typical_semester, required_in_track) VALUES
('BM_101', 'BM_REQUIRED', 'Business Calculus',                            '商用微積分',         3, 1, 1, TRUE),
('BM_102', 'BM_REQUIRED', 'Principles of Economics - Macroeconomics',     '經濟學原理-總體篇',  3, 1, 1, TRUE),
('BM_103', 'BM_REQUIRED', 'Principles of Accounting I',                   '會計學原理(一)',     3, 1, 1, TRUE),
('BM_104', 'BM_REQUIRED', 'Management',                                   '管理學',             3, 1, 1, TRUE),
('BM_105', 'BM_REQUIRED', 'International Business Communication',         '國際商務溝通',       3, 1, 2, TRUE),
('BM_106', 'BM_REQUIRED', 'Statistics I',                                  '統計學(一)',         3, 1, 2, TRUE),
('BM_107', 'BM_REQUIRED', 'Principles of Accounting II',                  '會計學原理(二)',     3, 1, 2, TRUE),
('BM_108', 'BM_REQUIRED', 'Principles of Economics - Microeconomics',     '經濟學原理-個體篇',  3, 1, 2, TRUE),
('BM_201', 'BM_REQUIRED', 'Business Law',                                 '商事法',             3, 2, 1, TRUE),
('BM_202', 'BM_REQUIRED', 'Marketing Management',                         '行銷管理',           3, 2, 1, TRUE),
('BM_203', 'BM_REQUIRED', 'Operations Research',                          '作業研究',           3, 2, 2, TRUE),
('BM_204', 'BM_REQUIRED', 'Human Resource Management',                    '人力資源管理',       3, 2, 2, TRUE),
('BM_205', 'BM_REQUIRED', 'Production and Operations Management',         '生產與作業管理',     3, 2, 2, TRUE),
('BM_301', 'BM_REQUIRED', 'Financial Management',                         '財務管理',           3, 3, 1, TRUE),
('BM_302', 'BM_REQUIRED', 'Business Ethics Seminar',                      '企業倫理講座',       1, 3, 2, TRUE),
('BM_401', 'BM_REQUIRED', 'Business Strategy and Analysis',               '企業策略與分析',     3, 4, 1, TRUE);

-- BM Strategy and Marketing Track
INSERT INTO course (course_code, program_id, name_en, name_zh, credits, typical_year, typical_semester, required_in_track) VALUES
('BM_E101', 'BM_TRACK_SM', 'Organizational Behavior',                       '組織行為',               3, 2, 1, FALSE),
('BM_E102', 'BM_TRACK_SM', 'Small and Medium Enterprise Management',        '中小企業管理',           3, 3, 1, FALSE),
('BM_E103', 'BM_TRACK_SM', 'Business Case Studies',                         '企業個案研究',           3, 3, 2, FALSE),
('BM_E104', 'BM_TRACK_SM', 'Technology Innovation and Platform Strategy',   '技術創新與平台策略',     3, 3, 1, FALSE),
('BM_E105', 'BM_TRACK_SM', 'Entrepreneurship Management',                   '創業管理',               3, 3, 2, FALSE),
('BM_E106', 'BM_TRACK_SM', 'Industry and Competitive Analysis',             '產業與競爭分析',         3, 3, 1, FALSE),
('BM_E107', 'BM_TRACK_SM', 'Innovation and Knowledge Management',           '創新與知識管理',         3, 3, 2, FALSE),
('BM_E108', 'BM_TRACK_SM', 'Company Visits',                                '企業參訪',               1, 3, 1, FALSE),
('BM_E109', 'BM_TRACK_SM', 'Business Ethics Decision Making',               '企業倫理決策',           3, 4, 1, FALSE),
('BM_E110', 'BM_TRACK_SM', 'Seminar: Business Topics',                      '專題討論：企業專題講座', 1, 4, 1, FALSE),
('BM_E111', 'BM_TRACK_SM', 'Statistics II',                                  '統計學(二)',             3, 2, 2, FALSE),
('BM_E112', 'BM_TRACK_SM', 'Management Mathematics',                        '管理數學',               3, 2, 1, FALSE),
('BM_E113', 'BM_TRACK_SM', 'Consumer Behavior',                             '消費者行為',             3, 3, 1, FALSE),
('BM_E114', 'BM_TRACK_SM', 'Business Logistics Management',                 '商業物流管理',           3, 3, 1, FALSE),
('BM_E115', 'BM_TRACK_SM', 'Channel Strategy and Management',               '通路策略與管理',         3, 3, 2, FALSE),
('BM_E116', 'BM_TRACK_SM', 'Marketing Planning Practice',                   '行銷企劃實務',           3, 3, 2, FALSE),
('BM_E117', 'BM_TRACK_SM', 'Market Analysis and Marketing Strategy',        '市場分析與行銷策略',     3, 4, 1, FALSE),
('BM_E118', 'BM_TRACK_SM', 'E-Commerce',                                    '電子商務',               3, 3, 1, FALSE),
('BM_E119', 'BM_TRACK_SM', 'Customer Relationship Management',              '顧客關係管理',           3, 3, 2, FALSE),
('BM_E120', 'BM_TRACK_SM', 'Service Marketing and Management',              '服務行銷與管理',         3, 3, 2, FALSE),
('BM_E121', 'BM_TRACK_SM', 'Total Quality Management',                      '全面品質管理',           3, 3, 1, FALSE);

-- BM Supply Chain and Distribution Track
INSERT INTO course (course_code, program_id, name_en, name_zh, credits, typical_year, typical_semester, required_in_track) VALUES
('BM_E201', 'BM_TRACK_SCD', 'Statistics II',                                '統計學(二)',             3, 2, 2, FALSE),
('BM_E202', 'BM_TRACK_SCD', 'Management Statistics',                        '管理統計學',             3, 3, 1, FALSE),
('BM_E203', 'BM_TRACK_SCD', 'Business Logistics Management',                '商業物流管理',           3, 3, 1, FALSE),
('BM_E204', 'BM_TRACK_SCD', 'Total Quality Management',                     '全面品質管理',           3, 3, 1, FALSE),
('BM_E205', 'BM_TRACK_SCD', 'Supply Chain Management',                      '供應鏈管理',             3, 3, 2, FALSE),
('BM_E206', 'BM_TRACK_SCD', 'Company Visits',                               '企業參訪',               1, 3, 1, FALSE),
('BM_E207', 'BM_TRACK_SCD', 'Seminar: Business Topics',                     '專題討論：企業專題講座', 1, 4, 1, FALSE),
('BM_E208', 'BM_TRACK_SCD', 'Technology Innovation and Platform Strategy',  '技術創新與平台策略',     3, 3, 1, FALSE),
('BM_E209', 'BM_TRACK_SCD', 'Customer Relationship Management',             '顧客關係管理',           3, 3, 2, FALSE),
('BM_E210', 'BM_TRACK_SCD', 'Purchasing and Supply Management',             '採購與供應管理',         3, 3, 1, FALSE),
('BM_E211', 'BM_TRACK_SCD', 'Management Mathematics',                       '管理數學',               3, 2, 1, FALSE),
('BM_E212', 'BM_TRACK_SCD', 'Channel Strategy and Management',              '通路策略與管理',         3, 3, 2, FALSE),
('BM_E213', 'BM_TRACK_SCD', 'Market Analysis and Marketing Strategy',       '市場分析與行銷策略',     3, 4, 1, FALSE),
('BM_E214', 'BM_TRACK_SCD', 'Warehouse Planning and Operations',            '倉儲規劃與營運系統',     3, 3, 2, FALSE),
('BM_E215', 'BM_TRACK_SCD', 'Decision Analysis and Management',             '決策分析與管理',         3, 3, 2, FALSE),
('BM_E216', 'BM_TRACK_SCD', 'Business Management Topics',                   '企業管理專題',           3, 4, 1, FALSE),
('BM_E217', 'BM_TRACK_SCD', 'Business Applications of Data Science',        '資料科學的商業運用',     3, 3, 2, FALSE),
('BM_E218', 'BM_TRACK_SCD', 'Workplace Experience',                         '職場體驗',               3, 4, 1, FALSE),
('BM_E219', 'BM_TRACK_SCD', 'E-Commerce',                                   '電子商務',               3, 3, 1, FALSE),
('BM_E220', 'BM_TRACK_SCD', 'Production Planning and Scheduling',           '生產計劃與排程',         3, 3, 2, FALSE);

-- =====================
-- CATEGORIES (already in schema.sql, included here for standalone seeding)
-- =====================
-- Categories are inserted in schema.sql. If running seed.sql separately:
-- INSERT INTO category ... (see schema.sql)
