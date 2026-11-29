"""Name normalising and matching, and the barangay key used by cross-checks.

Plain code, no model. Exact token matching only: never fuzzy-match a customer.
"""
import re
import unicodedata

ALIASES = {"ma": "maria", "sto": "santo", "sta": "santa"}
SUFFIXES = {"jr", "sr", "ii", "iii", "iv"}


def _ascii_lower(s: str) -> str:
    return unicodedata.normalize("NFKD", s).encode("ascii", "ignore").decode().lower()


def norm_tokens(name: str):
    toks = [ALIASES.get(t, t) for t in re.split(r"[^a-z]+", _ascii_lower(name or "")) if t]
    return [t for t in toks if t not in SUFFIXES]


def names_match(applicant: str, on_doc) -> bool:
    """Every applicant token longer than one letter appears on the document (initials ignored)."""
    if not on_doc:
        return False
    need = [t for t in norm_tokens(applicant) if len(t) > 1]
    have = set(norm_tokens(on_doc))
    return bool(need) and all(t in have for t in need)


def names_equal(a: str, b: str) -> bool:
    """Same set of tokens longer than one letter (used for exact bank-record lookup)."""
    sa = {t for t in norm_tokens(a) if len(t) > 1}
    sb = {t for t in norm_tokens(b) if len(t) > 1}
    return bool(sa) and sa == sb


def barangay_key(address):
    """'Sitio Ilaya, Brgy. San Isidro, Sample Town' -> 'san isidro'. None if no address."""
    if not address or not str(address).strip():
        return None
    parts = [p.strip() for p in _ascii_lower(str(address)).split(",")]
    part = next((p for p in parts if "brgy" in p or "barangay" in p), parts[0])
    part = re.sub(r"\b(brgy|barangay)\b", " ", part.replace(".", " "))
    key = " ".join(part.split())
    return key or None
