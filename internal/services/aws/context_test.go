package aws

import "testing"

func TestAWSSecretKeyContextMatchesCommonAliases(t *testing.T) {
	for _, label := range []string{
		"cred", "creds", "secretaccesskey", "awssecretaccesskey", "secretkey",
		"AWS_SECRET_ACCESS_KEY", "awsSecretAccessKey",
	} {
		if !hasSecretKeyContext(label + "=value", len(label)+1, len(label)+6) {
			t.Errorf("hasSecretKeyContext did not match alias %q", label)
		}
	}
}

func TestAWSSecretKeyContextRejectsGenericAbbreviation(t *testing.T) {
	if hasSecretKeyContext("sec=value", 4, 9) {
		t.Error("hasSecretKeyContext unexpectedly matched generic abbreviation sec")
	}
}
