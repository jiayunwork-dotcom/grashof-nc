package verify

import "testing"

func TestRunAllChecks(t *testing.T) {
	checks := RunAll()
	if !AllPass(checks) {
		for _, check := range checks {
			if !check.OK {
				t.Logf("%s: %s", check.Name, check.Message)
			}
		}
		t.Fatal("not all checks pass")
	}
}

func TestCheckDeltaTZero(t *testing.T) {
	if !CheckDeltaTZero().OK {
		t.Fatal("delta zero check failed")
	}
}

func TestCheckHeightCube(t *testing.T) {
	if !CheckHeightCube().OK {
		t.Fatal("height cube check failed")
	}
}

func TestCheckDeltaDouble(t *testing.T) {
	if !CheckDeltaDouble().OK {
		t.Fatal("delta double check failed")
	}
}

func TestCheckRegimeSwitch(t *testing.T) {
	if !CheckRegimeSwitch().OK {
		t.Fatal("regime switch check failed")
	}
}

func TestCheckNuPositive(t *testing.T) {
	if !CheckNuPositive().OK {
		t.Fatal("Nu positive check failed")
	}
}

func TestCheckWallExample(t *testing.T) {
	if !CheckWallExample().OK {
		t.Fatal("wall example check failed")
	}
}

func TestCheckPrandtl(t *testing.T) {
	if !CheckPrandtlFormula().OK {
		t.Fatal("Prandtl check failed")
	}
}

func TestCheckIdealGasBeta(t *testing.T) {
	if !CheckIdealGasBeta().OK {
		t.Fatal("ideal gas check failed")
	}
}

func TestCheckValidation(t *testing.T) {
	if !CheckValidationRejects().OK {
		t.Fatal("validation check failed")
	}
}
