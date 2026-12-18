# OACP v1.1 positive conformance exchange

**Review branch conformance fixture. Every identity and public key is test-only. Never load these keys into a production trust store. Private signing material is not distributed here.**

This supplement targets the stable `oacp.v1_1` schema and specification from public docs revision `139974b13857e7820613c6212d3e9cad2f70a6d2`. It exercises a data-only handoff, with no requested effects, and a first reconciliation receipt. No live receiver, activation, authorization, transport, historical binding, or trust provisioning is qualified.

## Read and reproduce

1. Read the [canonical processing rules](https://ckodex-labs.github.io/ckx-oacp-docs/spec.html#signed) and use the pinned `continuity.proto`. The four OACP payloads are `records/{capsule,offer,decision,receipt}.payload.json`. Do not add a trailing newline. Encode your own source objects and compare exact bytes. The fixture exercises symbolic enums, decimal-string uint64 fields, padded Base64, a timestamp with three fractional digits, repeated field order, and absent or default fields.
2. Check `manifest.json` for the payload and envelope media type, decimal byte count, and Base64 raw SHA-384 per record. Compare `records/*.pae` with independently constructed DSSE inputs. Verify signatures using the explicit, isolated fixture profile in `test-only/profile.json`, choosing the expected test public key by authenticated role in that profile, not by trusting the envelope key ID.
3. Rebuild the capsule's disclosure projection by removing `disclosureProjectionDigest` and `disclosure.releaseDecision`, then compare the exact bytes. The bundle includes one synthetic **external** release authorization, its own DSSE envelope, and its test release key. Its media type and role are fixture-local, not a new OACP wire type or production release policy. The artifact is the fixed `records/subject.txt`.
4. The offer links both capsule identities. The decision is **accepted as data**, referring to the capsule and offer payloads. The first receipt binds those payloads plus the decision payload and reconciles the exact subject. Do not begin execution. The clock is intentionally fixed by the test profile; applying a live wall clock should not turn this historical fixture into a current offer.
5. The existing public `decision-vector.json` stays a signature-layer positive and record-layer negative. It must not be accepted as an exchange.

## Local verification

The stored expectations were generated with Python's encoder over an ASCII-only fixture domain and OpenSSL 3.5.10 pure ML-DSA-87. The separate verifier uses Go dynamic ProtoJSON, its own JSON/PAE/digest reconstruction, and CIRCL ML-DSA-87. It checks original bytes and links, not whether two randomized signatures have equal bytes. This is a cross-implementation local check, not an outside review, and the fixture verifier is not a general JCS or OACP validator.

```sh
shasum -a 384 -c SHA384SUMS
cd verify
GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go run -mod=readonly . ..
```

The Go instructions assume the two pinned modules and their dependencies are already cached. The provided signature bytes and manifest are a fixed comparison fixture.

## Proposed publication change

Add one conformance link from the canonical spec's worked cases and from the AI reading guide, retain the existing negative dependency vector, and mirror the new bundle in the derived reading copy. No protocol version or schema change. Have an implementer reproduce the canonical bytes and independently resolve all record references before treating it as an interoperability baseline.
