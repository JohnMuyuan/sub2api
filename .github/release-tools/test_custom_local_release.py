"""Unit tests for independent SemVer versioning in local_release.py."""

import unittest

import local_release


class LocalReleaseVersionTest(unittest.TestCase):
    def test_starts_at_1_0_0_when_only_legacy_calver_or_zero_major_tags_exist(self):
        tags = ["v2026.12.62", "v2026.12.61", "v2026.11.54", "v0.1.99"]
        self.assertEqual(local_release.next_semver(tags), "1.0.0")
        self.assertEqual(local_release.next_semver([]), "1.0.0")
        self.assertEqual(local_release.next_semver(tags, bump="minor"), "1.0.0")

    def test_bumps_patch_minor_major_numerically(self):
        tags = ["v2026.12.62", "v1.0.2", "v1.0.10", "v1.0.9"]
        self.assertEqual(local_release.next_semver(tags, bump="patch"), "1.0.11")
        self.assertEqual(local_release.next_semver(tags, bump="minor"), "1.1.0")
        self.assertEqual(local_release.next_semver(tags, bump="major"), "2.0.0")

    def test_ignores_prerelease_or_malformed_tags_for_auto_bump(self):
        tags = ["v1.1.2-rc.1", "v1.1.1", "invalid"]
        self.assertEqual(local_release.next_semver(tags), "1.1.2")

    def test_validate_version(self):
        self.assertEqual(local_release.validate_version("v1.0.0"), "1.0.0")
        self.assertEqual(local_release.validate_version(" 1.2.1-beta.1 "), "1.2.1-beta.1")
        for bad in ("", "1.0", "v1", "abc", "1.0.0_1"):
            with self.assertRaises(ValueError):
                local_release.validate_version(bad)


if __name__ == "__main__":
    unittest.main()
