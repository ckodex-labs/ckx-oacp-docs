package main

import (
	"bytes"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/cloudflare/circl/sign/mldsa/mldsa87"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

type obj = map[string]any

const ctx = "urn:ckodex:oacp:sovereign:continuity:dsse:v1.1"
const prefix = "application/vnd.ckodex.oacp.v1.1."
const releaseType = "application/vnd.example.invalid.oacp-fixture.release+json"
const dsse = "application/vnd.dsse.envelope.v1+json"

var root string

func require(ok bool, reason string) {
	if !ok {
		log.Fatal(reason)
	}
}

func read(path string) []byte {
	b, err := os.ReadFile(filepath.Join(root, path))
	require(err == nil, fmt.Sprint(err))
	return b
}

func object(data []byte) obj {
	var o obj
	require(json.Unmarshal(data, &o) == nil && o != nil, "invalid JSON object")
	return o
}

// The fixture is confined to ASCII strings and keys, objects, arrays and booleans.
func canon(o obj) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	require(enc.Encode(o) == nil, "cannot encode fixture JSON")
	return bytes.TrimSuffix(buf.Bytes(), []byte{10})
}

func b64(v []byte) string { return base64.StdEncoding.EncodeToString(v) }

func raw(v any) []byte {
	s, ok := v.(string)
	require(ok, "non-string Base64")
	out, err := base64.StdEncoding.Strict().DecodeString(s)
	require(err == nil && b64(out) == s, "noncanonical Base64")
	return out
}

func digest(b []byte) obj {
	x := sha512.Sum384(b)
	return obj{"algorithm": "DIGEST_ALGORITHM_SHA384", "value": b64(x[:])}
}

func ref(media string, b []byte) obj {
	return obj{"mediaType": media, "sizeBytes": fmt.Sprint(len(b)), "digest": digest(b)}
}

func pae(media string, p []byte) []byte {
	return append([]byte(fmt.Sprintf("DSSEv1 %d %s %d ", len(media), media, len(p))), p...)
}

func equal(a, b any, reason string) { require(reflect.DeepEqual(a, b), reason) }

func principal(r string) obj { return obj{"principalId": r, "trustDomain": r + ".example.invalid"} }

func schema() protoreflect.FileDescriptor {
	set := new(descriptorpb.FileDescriptorSet)
	require(proto.Unmarshal(read("schema.pb"), set) == nil, "bad descriptor set")
	files, err := protodesc.NewFiles(set)
	require(err == nil, fmt.Sprint(err))
	f, err := files.FindFileByPath("continuity.proto")
	require(err == nil, fmt.Sprint(err))
	return f
}

func protoCheck(schema protoreflect.FileDescriptor, name string, payload []byte) {
	md := schema.Messages().ByName(protoreflect.Name(name))
	require(md != nil, "missing proto descriptor")
	m := dynamicpb.NewMessage(md)
	require(protojson.Unmarshal(payload, m) == nil, "schema parse failed: "+name)
	out, err := protojson.Marshal(m)
	require(err == nil && bytes.Equal(canon(object(out)), payload), "schema roundtrip bytes differ: "+name)
}

func verifyRecord(name, media, role string, profile, manifest obj) (obj, obj) {
	stem := "records/" + name
	payload, env := read(stem+".payload.json"), read(stem+".envelope.json")
	p, e := object(payload), object(env)
	require(bytes.Equal(canon(p), payload) && bytes.Equal(canon(e), env), "noncanonical: "+name)
	require(len(e) == 3 && e["payloadType"] == media && bytes.Equal(raw(e["payload"]), payload), "wrong envelope: "+name)
	signatures := e["signatures"].([]any)
	require(len(signatures) == 1, "wrong signature count")
	entry := signatures[0].(obj)
	require(len(entry) == 2 && entry["keyid"] == "fixture-"+role, "wrong fixture key hint")
	roleKey := profile["keys"].(obj)[role].(obj)
	equal(roleKey["principal"], principal(role), "profile role mismatch")
	var pk mldsa87.PublicKey
	key := read("test-only/" + role + ".public.bin")
	sig := raw(entry["sig"])
	input := pae(media, payload)
	require(len(key) == 2592 && len(sig) == 4627 && pk.UnmarshalBinary(key) == nil, "wrong key/signature")
	require(bytes.Equal(input, read(stem+".pae")) && mldsa87.Verify(&pk, input, []byte(ctx), sig), "signature or PAE: "+name)
	require(!mldsa87.Verify(&pk, input, nil, sig), "empty context accepted")
	require(!mldsa87.Verify(&pk, pae("application/vnd.example.invalid.wrong+json", payload), []byte(ctx), sig), "wrong media accepted")
	wrongRole := "release"
	if role == wrongRole {
		wrongRole = "source"
	}
	var wrong mldsa87.PublicKey
	require(wrong.UnmarshalBinary(read("test-only/"+wrongRole+".public.bin")) == nil && !mldsa87.Verify(&wrong, input, []byte(ctx), sig), "wrong signer accepted")
	links := obj{"payload": ref(media, payload), "envelope": ref(dsse, env)}
	equal(manifest["records"].(obj)[name].(obj)["reference"], links, "published expected digest or length differs: "+name)
	return p, links
}

func checkCapsule(cap, release, releaseRef, manifest obj) obj {
	equal(cap["source"], principal("source"), "capsule source")
	dis := cap["disclosure"].(obj)
	for _, k := range []string{"recipientTrustDomain", "purpose", "classification", "permittedLocalities", "retainUntil", "handlingRequirements"} {
		equal(dis[k], release[k], "release not bound to "+k)
	}
	equal(release["source"], cap["source"], "wrong released source")
	equal(release["issuer"], principal("release"), "wrong release issuer")
	equal(dis["releaseDecision"], obj{"issuer": principal("release"), "record": releaseRef["envelope"]}, "release reference mismatch")
	equal(release["validUntil"], cap["expiresAt"], "fixture release validity mismatch")
	projection := object(canon(cap))
	delete(projection, "disclosureProjectionDigest")
	delete(projection["disclosure"].(obj), "releaseDecision")
	projected := canon(projection)
	require(bytes.Equal(projected, read("records/disclosure-projection.json")), "projection bytes mismatch")
	equal(digest(projected), cap["disclosureProjectionDigest"], "projection digest mismatch")
	equal(ref(prefix+"disclosure-projection+json", projected), release["projection"], "release projection mismatch")
	equal(manifest["disclosureProjection"], release["projection"], "manifest projection mismatch")
	subs := cap["subjects"].([]any)
	require(len(subs) == 1 && len(cap["fidelity"].([]any)) == 7, "fixture coverage")
	sub := subs[0].(obj)
	equal(sub["artifact"], ref("text/plain", read("records/subject.txt")), "artifact mismatch")
	equal(sub["artifact"], manifest["subject"], "manifest subject mismatch")
	return sub
}

func checkExchange(cap, off, dec, receipt, capRef, offRef, decRef, sub, profile obj) {
	equal(off["capsule"], capRef, "offer must link exact signed capsule")
	equal(off["sender"], cap["source"], "wrong offer sender")
	equal(off["intendedReceiver"], principal("receiver"), "wrong audience")
	equal(off["purpose"], profile["purpose"], "fixture purpose mismatch")
	require(len(raw(off["nonce"])) >= 16 && off["requestedEffectClasses"] == nil, "fixture requested effects")
	equal(dec["receiver"], principal("receiver"), "wrong decision receiver")
	equal(dec["disposition"], "HANDOFF_DISPOSITION_ACCEPTED_AS_DATA", "wrong disposition")
	for _, x := range []obj{dec, receipt} {
		equal(x["offer"], offRef["payload"], "offer payload link")
		equal(x["capsule"], capRef["payload"], "capsule payload link")
	}
	equal(receipt["decision"], decRef["payload"], "decision payload link")
	equal(receipt["issuer"], principal("receiver"), "wrong receipt issuer")
	equal(receipt["continuityId"], cap["identity"].(obj)["continuityId"], "wrong continuity")
	obs := receipt["reconciliation"].(obj)["subjects"].([]any)
	require(len(obs) == 1 && receipt["activation"] == nil && receipt["predecessors"] == nil, "not first reconciliation")
	equal(obs[0], obj{"subjectId": sub["subjectId"], "observed": sub, "match": "SUBJECT_MATCH_MATCHED"}, "subject observation failed")
	times := []any{cap["createdAt"], off["issuedAt"], dec["decidedAt"], receipt["issuedAt"], profile["clock"], off["expiresAt"], cap["expiresAt"]}
	for i := 1; i < len(times); i++ {
		require(strings.Compare(times[i-1].(string), times[i].(string)) < 0, "fixture clock order")
	}
}

func main() {
	require(len(os.Args) == 2, "usage: go run . FIXTURE_ROOT")
	root = os.Args[1]
	f := schema()
	manifest, profile := object(read("manifest.json")), object(read("test-only/profile.json"))
	equal(profile["operationalAuthority"], false, "test profile must grant no authority")
	equal(manifest["context"], ctx, "context mismatch")
	release, rr := verifyRecord("release", releaseType, "release", profile, manifest)
	cap, cr := verifyRecord("capsule", prefix+"capsule+json", "source", profile, manifest)
	off, or := verifyRecord("offer", prefix+"offer+json", "source", profile, manifest)
	dec, dr := verifyRecord("decision", prefix+"decision+json", "receiver", profile, manifest)
	receipt, _ := verifyRecord("receipt", prefix+"receipt+json", "receiver", profile, manifest)
	for i, name := range []string{"capsule", "offer", "decision", "receipt"} {
		protoCheck(f, []string{"ContinuationCapsule", "HandoffOffer", "HandoffDecision", "ContinuationReceipt"}[i], read("records/"+name+".payload.json"))
	}
	sub := checkCapsule(cap, release, rr, manifest)
	checkExchange(cap, off, dec, receipt, cr, or, dr, sub, profile)
	fmt.Println("PASS: 4 ProtoJSON byte round trips; 5 FIPS 204 signatures; 15 signature negatives; exact dependency links, projection and reconciliation; no authorization")
}
