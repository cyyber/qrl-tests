package contracts

// Regenerate the source-controlled Hyperion artifacts.
// The compiler must be cyyber/hyperion@52ac0409.
//
//go:generate sh -c "hypc --version 2>&1 | grep -Fq commit.52ac0409 || { echo 'hypc from cyyber/hyperion@52ac0409 is required; found:' >&2; hypc --version >&2; exit 1; }"
//go:generate hypc --abi --bin --no-cbor-metadata --overwrite -o . ConsoleProbe.hyp
