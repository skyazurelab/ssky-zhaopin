"""gen_ddl 语句切分器的回归测试。

运行：
    python -m unittest discover -s tools/db -p "test_*.py" -v

CI 的 check-ddl job 会执行同一命令，防止生成器在字符串 / 注释边界上悄悄回归。
"""

import unittest

from gen_ddl import (
    _iter_statements,
    _quotes_open,
    convert_mysql_file_to_dm,
    convert_mysql_file_to_opengauss,
)


class IterStatementsTest(unittest.TestCase):
    def test_semicolon_inside_string(self):
        raw = "INSERT INTO t VALUES ('a;b');\nSELECT 1;\n"
        self.assertEqual(
            _iter_statements(raw),
            ["INSERT INTO t VALUES ('a;b')", "SELECT 1"],
        )

    def test_double_dash_inside_string(self):
        raw = "INSERT INTO t VALUES ('a--b');\nSELECT 1;\n"
        self.assertEqual(
            _iter_statements(raw),
            ["INSERT INTO t VALUES ('a--b')", "SELECT 1"],
        )

    def test_escaped_quote_keeps_string_open(self):
        raw = "INSERT INTO t VALUES ('a\\'b;c');\nSELECT 1;\n"
        self.assertEqual(
            _iter_statements(raw),
            ["INSERT INTO t VALUES ('a\\'b;c')", "SELECT 1"],
        )

    def test_doubled_quote_escape(self):
        raw = "INSERT INTO t VALUES ('it''s; fine');\nSELECT 1;\n"
        self.assertEqual(
            _iter_statements(raw),
            ["INSERT INTO t VALUES ('it''s; fine')", "SELECT 1"],
        )

    def test_crlf_line_endings(self):
        raw = "SELECT 1;\r\nSELECT 2;\r\n"
        self.assertEqual(_iter_statements(raw), ["SELECT 1", "SELECT 2"])

    def test_semicolon_inside_block_comment(self):
        raw = "/*\n ; block comment ;\n*/\nSELECT 1;\n"
        self.assertEqual(_iter_statements(raw), ["/*\n ; block comment ;\n*/\nSELECT 1"])

    def test_apostrophe_inside_block_comment(self):
        # 块注释里的单引号不能影响后续语句的切分。
        raw = "/* it's ; a comment */\nSELECT 1;\n"
        self.assertEqual(_iter_statements(raw), ["/* it's ; a comment */\nSELECT 1"])

    def test_comments_are_skipped_before_first_statement(self):
        raw = "-- header; with semicolon\n\nSELECT 1;\n"
        self.assertEqual(_iter_statements(raw), ["SELECT 1"])

    def test_trailing_statement_without_semicolon(self):
        self.assertEqual(_iter_statements("SELECT 1"), ["SELECT 1"])

    def test_empty_input(self):
        self.assertEqual(_iter_statements(""), [])


class QuotesOpenTest(unittest.TestCase):
    def test_open_and_close(self):
        self.assertTrue(_quotes_open("VALUES ('abc", False))
        self.assertFalse(_quotes_open("abc');", True))

    def test_escaped_quote_does_not_close(self):
        self.assertTrue(_quotes_open("'a\\'b", False))
        self.assertFalse(_quotes_open("'a\\'b';", False))

    def test_doubled_quote_does_not_close(self):
        self.assertTrue(_quotes_open("'it''s", False))
        self.assertFalse(_quotes_open("'it''s';", False))

    def test_unrelated_line_keeps_state(self):
        self.assertTrue(_quotes_open("no quotes here", True))
        self.assertFalse(_quotes_open("no quotes here", False))


class DmVarcharCharSemanticsTest(unittest.TestCase):
    def test_varchar_uses_char_length_semantics(self):
        raw = (
            "CREATE TABLE `t` (\n"
            "  `id` bigint unsigned NOT NULL AUTO_INCREMENT,\n"
            "  `name` varchar(200) NOT NULL DEFAULT '',\n"
            "  `note` varchar(100) DEFAULT NULL,\n"
            "  PRIMARY KEY (`id`)\n"
            ") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
        )
        out = convert_mysql_file_to_dm(raw)
        self.assertIn('"name" varchar(200 CHAR) NOT NULL', out)
        self.assertIn('"note" varchar(100 CHAR)', out)
        self.assertNotIn("varchar(200) ", out)


class OpenGaussSerialTest(unittest.TestCase):
    def test_identity_column_becomes_bigserial(self):
        raw = (
            "CREATE TABLE `t` (\n"
            "  `id` bigint unsigned NOT NULL AUTO_INCREMENT,\n"
            "  `title` varchar(100) NOT NULL DEFAULT '',\n"
            "  `payload` json DEFAULT NULL,\n"
            "  PRIMARY KEY (`id`),\n"
            "  KEY `idx_title` (`title`)\n"
            ") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='测试表';\n"
        )
        out = convert_mysql_file_to_opengauss(raw)
        self.assertIn('"id" bigserial NOT NULL', out)
        self.assertNotIn("GENERATED", out.upper())
        self.assertIn('"payload" jsonb', out)
        self.assertIn('CREATE INDEX "t_idx_title" ON "t" ("title");', out)
        self.assertIn("COMMENT ON TABLE \"t\" IS '测试表';", out)

    def test_non_bigint_auto_increment_uses_matching_serial(self):
        raw = (
            "CREATE TABLE `s` (\n"
            "  `id` int unsigned NOT NULL AUTO_INCREMENT,\n"
            "  PRIMARY KEY (`id`)\n"
            ") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
        )
        out = convert_mysql_file_to_opengauss(raw)
        self.assertIn('"id" serial NOT NULL', out)
        self.assertNotIn("GENERATED", out.upper())


if __name__ == "__main__":
    unittest.main()
