# Usage: .\newday.ps1 7   -> scaffolds day7/ matching the existing layout
param([Parameter(Mandatory)][int]$Day)
$d = "day$Day"
if (Test-Path $d) { throw "$d already exists" }
New-Item -ItemType Directory "$d/cmd/input" | Out-Null
$mod = "github.com/nabinkatwal7/advent-of-code-2025/$d"
Set-Content "$d/go.mod" "module $mod`n`ngo 1.25.5`n"
Set-Content "$d/main.go" "package main`n`nimport `"$mod/cmd`"`n`nfunc main() {`n`tcmd.Part1()`n}`n"
Set-Content "$d/cmd/Part1.go" "package cmd`n`nimport (`n`t`"fmt`"`n`t`"log`"`n`t`"os`"`n)`n`nfunc Part1() {`n`tdata, err := os.ReadFile(`"cmd/input/input.txt`")`n`tif err != nil {`n`t`tlog.Fatal(err)`n`t}`n`tfmt.Println(len(data))`n}`n"
New-Item "$d/cmd/input/input.txt" -ItemType File | Out-Null
Write-Host "Created $d - paste puzzle input into $d/cmd/input/input.txt, then: cd $d; go run ."
