# Test catalogue — tagged-urn/tagged-urn-go

Generated from the test catalogue. Edit the tests, not this file.

120 tests: 120 numbered, 0 unnumbered.

## Numbered

| Number | Repository | Language | Test | Location | Description |
|---|---|---|---|---|---|
| TEST392 | tagged-urn/tagged-urn-go | go | `Test0392_LeastUpperBound` | tagged_urn_test.go:2191 | TEST0392: the bound of several URNs: the values they share, a key every one sets to differing values as the set of those values, the coarser of two comparable URNs, nothing for none, and another prefix refused |
| TEST501 | tagged-urn/tagged-urn-go | go | `Test0501_TaggedUrnCreation` | tagged_urn_test.go:17 | TEST0501: Tagged urn creation |
| TEST502 | tagged-urn/tagged-urn-go | go | `Test0502_CustomPrefix` | tagged_urn_test.go:37 | TEST0502: Custom prefix |
| TEST503 | tagged-urn/tagged-urn-go | go | `Test0503_PrefixCaseInsensitive` | tagged_urn_test.go:47 | TEST0503: Prefix case insensitive |
| TEST504 | tagged-urn/tagged-urn-go | go | `Test0504_PrefixMismatchError` | tagged_urn_test.go:63 | TEST0504: Prefix mismatch error |
| TEST505 | tagged-urn/tagged-urn-go | go | `Test0505_BuilderWithPrefix` | tagged_urn_test.go:77 | TEST0505: Builder with prefix |
| TEST506 | tagged-urn/tagged-urn-go | go | `Test0506_UnquotedValuesLowercased` | tagged_urn_test.go:544 | TEST0506: Unquoted values lowercased |
| TEST507 | tagged-urn/tagged-urn-go | go | `Test0507_QuotedValuesPreserveCase` | tagged_urn_test.go:573 | TEST0507: Quoted values preserve case |
| TEST508 | tagged-urn/tagged-urn-go | go | `Test0508_QuotedValueSpecialChars` | tagged_urn_test.go:602 | TEST0508: Quoted value special chars |
| TEST509 | tagged-urn/tagged-urn-go | go | `Test0509_QuotedValueEscapeSequences` | tagged_urn_test.go:626 | TEST0509: Quoted value escape sequences |
| TEST510 | tagged-urn/tagged-urn-go | go | `Test0510_MixedQuotedUnquoted` | tagged_urn_test.go:650 | TEST0510: Mixed quoted unquoted |
| TEST511 | tagged-urn/tagged-urn-go | go | `Test0511_UnterminatedQuoteError` | tagged_urn_test.go:664 | TEST0511: Unterminated quote error |
| TEST512 | tagged-urn/tagged-urn-go | go | `Test0512_InvalidEscapeSequenceError` | tagged_urn_test.go:674 | TEST0512: Invalid escape sequence error |
| TEST513 | tagged-urn/tagged-urn-go | go | `Test0513_SerializationSmartQuoting` | tagged_urn_test.go:692 | TEST0513: Serialization smart quoting |
| TEST514 | tagged-urn/tagged-urn-go | go | `Test0514_RoundTripSimple` | tagged_urn_test.go:725 | TEST0514: Round trip simple |
| TEST515 | tagged-urn/tagged-urn-go | go | `Test0515_RoundTripQuoted` | tagged_urn_test.go:736 | TEST0515: Round trip quoted |
| TEST516 | tagged-urn/tagged-urn-go | go | `Test0516_RoundTripEscapes` | tagged_urn_test.go:750 | TEST0516: Round trip escapes |
| TEST517 | tagged-urn/tagged-urn-go | go | `Test0517_PrefixRequired` | tagged_urn_test.go:97 | TEST0517: Prefix required |
| TEST518 | tagged-urn/tagged-urn-go | go | `Test0518_TrailingSemicolonEquivalence` | tagged_urn_test.go:123 | TEST0518: Trailing semicolon equivalence |
| TEST519 | tagged-urn/tagged-urn-go | go | `Test0519_CanonicalStringFormat` | tagged_urn_test.go:88 | TEST0519: Canonical string format |
| TEST520 | tagged-urn/tagged-urn-go | go | `Test0520_TagMatching` | tagged_urn_test.go:169 | TEST0520: Tag matching |
| TEST521 | tagged-urn/tagged-urn-go | go | `Test0521_MatchingCaseSensitiveValues` | tagged_urn_test.go:764 | TEST0521: Matching case sensitive values |
| TEST522 | tagged-urn/tagged-urn-go | go | `Test0522_MissingTagHandling` | tagged_urn_test.go:203 | TEST0522: Missing tag handling |
| TEST523 | tagged-urn/tagged-urn-go | go | `Test0523_Specificity` | tagged_urn_test.go:244 | TEST0523: Specificity |
| TEST524 | tagged-urn/tagged-urn-go | go | `Test0524_Builder` | tagged_urn_test.go:341 | TEST0524: Builder |
| TEST525 | tagged-urn/tagged-urn-go | go | `Test0525_BuilderPreservesCase` | tagged_urn_test.go:788 | TEST0525: Builder preserves case |
| TEST526 | tagged-urn/tagged-urn-go | go | `Test0526_Compatibility` | tagged_urn_test.go:288 | TEST0526: Compatibility |
| TEST527 | tagged-urn/tagged-urn-go | go | `Test0527_BestMatch` | tagged_urn_test.go:468 | TEST0527: Find best matching URN by specificity from a list of candidates |
| TEST528 | tagged-urn/tagged-urn-go | go | `Test0528_MergeAndSubset` | tagged_urn_test.go:409 | TEST0528: Merge two URNs and extract a subset of tags |
| TEST529 | tagged-urn/tagged-urn-go | go | `Test0529_MergePrefixMismatch` | tagged_urn_test.go:427 | TEST0529: Merge prefix mismatch |
| TEST530 | tagged-urn/tagged-urn-go | go | `Test0530_WildcardTag` | tagged_urn_test.go:385 | TEST0530: Wildcard tag |
| TEST531 | tagged-urn/tagged-urn-go | go | `Test0531_EmptyTaggedUrn` | tagged_urn_test.go:847 | TEST0531: Empty tagged urn |
| TEST532 | tagged-urn/tagged-urn-go | go | `Test0532_EmptyWithCustomPrefix` | tagged_urn_test.go:885 | TEST0532: Empty with custom prefix |
| TEST533 | tagged-urn/tagged-urn-go | go | `Test0533_ExtendedCharacterSupport` | tagged_urn_test.go:893 | TEST0533: Extended character support |
| TEST534 | tagged-urn/tagged-urn-go | go | `Test0534_WildcardRestrictions` | tagged_urn_test.go:918 | TEST0534: Wildcard restrictions |
| TEST535 | tagged-urn/tagged-urn-go | go | `Test0535_DuplicateKeyRejection` | tagged_urn_test.go:938 | TEST0535: Duplicate key rejection |
| TEST536 | tagged-urn/tagged-urn-go | go | `Test0536_NumericKeyRestriction` | tagged_urn_test.go:949 | TEST0536: Numeric key restriction |
| TEST537 | tagged-urn/tagged-urn-go | go | `Test0537_EmptyValueError` | tagged_urn_test.go:976 | TEST0537: Empty value error |
| TEST538 | tagged-urn/tagged-urn-go | go | `Test0538_HasTagCaseSensitive` | tagged_urn_test.go:804 | TEST0538: Has tag case sensitive |
| TEST539 | tagged-urn/tagged-urn-go | go | `Test0539_WithTagPreservesValue` | tagged_urn_test.go:821 | TEST0539: With tag preserves value |
| TEST541 | tagged-urn/tagged-urn-go | go | `Test0541_BuilderRejectsEmptyValue` | tagged_urn_test.go:2184 | TEST: Builder rejects empty value |
| TEST542 | tagged-urn/tagged-urn-go | go | `Test0542_SemanticEquivalence` | tagged_urn_test.go:833 | TEST0542: Semantic equivalence |
| TEST543 | tagged-urn/tagged-urn-go | go | `Test0543_MatchingSemantics_Test1_ExactMatch` | tagged_urn_test.go:1010 | MATCHING SEMANTICS SPECIFICATION TESTS These 9 tests verify the exact matching semantics from RULES.md Sections 12-17 All implementations (Rust, Go, JS, ObjC) must pass these identically |
| TEST544 | tagged-urn/tagged-urn-go | go | `Test0544_MatchingSemantics_Test2_InstanceMissingTag` | tagged_urn_test.go:1027 | TEST0544: Matching semantics  test2  instance missing tag |
| TEST545 | tagged-urn/tagged-urn-go | go | `Test0545_MatchingSemantics_Test3_UrnHasExtraTag` | tagged_urn_test.go:1054 | TEST0545: Matching semantics  test3  urn has extra tag |
| TEST546 | tagged-urn/tagged-urn-go | go | `Test0546_MatchingSemantics_Test4_RequestHasWildcard` | tagged_urn_test.go:1071 | TEST0546: Matching semantics  test4  request has wildcard |
| TEST547 | tagged-urn/tagged-urn-go | go | `Test0547_MatchingSemantics_Test5_UrnHasWildcard` | tagged_urn_test.go:1088 | TEST0547: Matching semantics  test5  urn has wildcard |
| TEST548 | tagged-urn/tagged-urn-go | go | `Test0548_MatchingSemantics_Test6_ValueMismatch` | tagged_urn_test.go:1106 | TEST0548: Matching semantics  test6  value mismatch |
| TEST549 | tagged-urn/tagged-urn-go | go | `Test0549_MatchingSemantics_Test7_PatternHasExtraTag` | tagged_urn_test.go:1123 | TEST0549: Matching semantics  test7  pattern has extra tag |
| TEST550 | tagged-urn/tagged-urn-go | go | `Test0550_MatchingSemantics_Test8_EmptyPatternMatchesAnything` | tagged_urn_test.go:1149 | TEST0550: Matching semantics  test8  empty pattern matches anything |
| TEST551 | tagged-urn/tagged-urn-go | go | `Test0551_MatchingSemantics_Test9_CrossDimensionConstraints` | tagged_urn_test.go:1178 | TEST0551: Matching semantics  test9  cross dimension constraints |
| TEST552 | tagged-urn/tagged-urn-go | go | `Test0552_MatchingDifferentPrefixesError` | tagged_urn_test.go:987 | TEST0552: Matching different prefixes error |
| TEST553 | tagged-urn/tagged-urn-go | go | `Test0553_ValuelessTagParsingSingle` | tagged_urn_test.go:1210 | VALUE-LESS TAG TESTS Value-less tags are equivalent to wildcard tags (key=*) |
| TEST554 | tagged-urn/tagged-urn-go | go | `Test0554_ValuelessTagParsingMultiple` | tagged_urn_test.go:1223 | TEST0554: Valueless tag parsing multiple |
| TEST555 | tagged-urn/tagged-urn-go | go | `Test0555_ValuelessTagMixedWithValued` | tagged_urn_test.go:1245 | TEST0555: Valueless tag mixed with valued |
| TEST556 | tagged-urn/tagged-urn-go | go | `Test0556_ValuelessTagAtEnd` | tagged_urn_test.go:1269 | TEST0556: Valueless tag at end |
| TEST557 | tagged-urn/tagged-urn-go | go | `Test0557_ValuelessTagEquivalenceToWildcard` | tagged_urn_test.go:1284 | TEST0557: Valueless tag equivalence to wildcard |
| TEST558 | tagged-urn/tagged-urn-go | go | `Test0558_ValuelessTagMatching` | tagged_urn_test.go:1299 | TEST0558: Valueless tag matching |
| TEST559 | tagged-urn/tagged-urn-go | go | `Test0559_ValuelessTagInPattern` | tagged_urn_test.go:1335 | TEST0559: Valueless tag in pattern |
| TEST560 | tagged-urn/tagged-urn-go | go | `Test0560_ValuelessTagSpecificity` | tagged_urn_test.go:1369 | TEST0560: Valueless tag specificity |
| TEST561 | tagged-urn/tagged-urn-go | go | `Test0561_ValuelessTagRoundtrip` | tagged_urn_test.go:1384 | TEST0561: Valueless tag roundtrip |
| TEST562 | tagged-urn/tagged-urn-go | go | `Test0562_ValuelessTagCaseNormalization` | tagged_urn_test.go:1397 | TEST0562: Valueless tag case normalization |
| TEST563 | tagged-urn/tagged-urn-go | go | `Test0563_EmptyValueStillError` | tagged_urn_test.go:1418 | TEST0563: Empty value still error |
| TEST564 | tagged-urn/tagged-urn-go | go | `Test0564_ValuelessTagCompatibility` | tagged_urn_test.go:1430 | TEST0564: Valueless tag compatibility |
| TEST565 | tagged-urn/tagged-urn-go | go | `Test0565_ValuelessNumericKeyStillRejected` | tagged_urn_test.go:1459 | TEST0565: Valueless numeric key still rejected |
| TEST566 | tagged-urn/tagged-urn-go | go | `Test0566_WhitespaceInInputRejected` | tagged_urn_test.go:1471 | TEST0566: Whitespace in input rejected |
| TEST567 | tagged-urn/tagged-urn-go | go | `Test0567_UnspecifiedQuestionMarkParsing` | tagged_urn_test.go:1516 | NEW SEMANTICS TESTS: ? (unspecified) and ! (must-not-have) |
| TEST568 | tagged-urn/tagged-urn-go | go | `Test0568_MustNotHaveExclamationParsing` | tagged_urn_test.go:1530 | TEST0568: Must not have exclamation parsing |
| TEST569 | tagged-urn/tagged-urn-go | go | `Test0569_QuestionMarkPatternMatchesAnything` | tagged_urn_test.go:1543 | TEST0569: Question mark pattern matches anything |
| TEST570 | tagged-urn/tagged-urn-go | go | `Test0570_QuestionMarkInInstance` | tagged_urn_test.go:1571 | TEST0570: Question mark in instance |
| TEST571 | tagged-urn/tagged-urn-go | go | `Test0571_MustNotHavePatternRequiresAbsent` | tagged_urn_test.go:1601 | TEST0571: Must not have pattern requires absent |
| TEST572 | tagged-urn/tagged-urn-go | go | `Test0572_MustNotHaveInInstance` | tagged_urn_test.go:1626 | TEST0572: Must not have in instance |
| TEST573 | tagged-urn/tagged-urn-go | go | `Test0573_FullCrossProductMatching` | tagged_urn_test.go:1654 | TEST0573: Full cross product matching |
| TEST574 | tagged-urn/tagged-urn-go | go | `Test0574_MixedSpecialValues` | tagged_urn_test.go:1704 | TEST0574: Mixed special values |
| TEST575 | tagged-urn/tagged-urn-go | go | `Test0575_SerializationRoundTripSpecialValues` | tagged_urn_test.go:1735 | TEST0575: Serialization round trip special values |
| TEST576 | tagged-urn/tagged-urn-go | go | `Test0576_CompatibilityWithSpecialValues` | tagged_urn_test.go:1755 | TEST0576: Compatibility with special values |
| TEST577 | tagged-urn/tagged-urn-go | go | `Test0577_SpecificityWithSpecialValues` | tagged_urn_test.go:1800 | TEST0577: Specificity with special values |
| TEST578 | tagged-urn/tagged-urn-go | go | `Test0578_EquivalentIdenticalTags` | tagged_urn_test.go:1858 | TEST0578: Equivalent URNs with identical tag sets |
| TEST579 | tagged-urn/tagged-urn-go | go | `Test0579_NotEquivalentWhenOneMoreSpecific` | tagged_urn_test.go:1870 | TEST0579: Non-equivalent URNs where one is more specific |
| TEST580 | tagged-urn/tagged-urn-go | go | `Test0580_ComparableSpecializationChain` | tagged_urn_test.go:1882 | TEST0580: Comparable URNs on the same specialization chain |
| TEST581 | tagged-urn/tagged-urn-go | go | `Test0581_IncomparableDifferentBranches` | tagged_urn_test.go:1894 | TEST0581: Incomparable URNs in different branches of the lattice |
| TEST582 | tagged-urn/tagged-urn-go | go | `Test0582_EquivalentImpliesComparable` | tagged_urn_test.go:1906 | TEST0582: Equivalent implies comparable but not vice versa |
| TEST583 | tagged-urn/tagged-urn-go | go | `Test0583_PrefixMismatchErrors` | tagged_urn_test.go:1928 | TEST0583: Prefix mismatch returns error for both relations |
| TEST584 | tagged-urn/tagged-urn-go | go | `Test0584_EmptyTagsComparableToAll` | tagged_urn_test.go:1938 | TEST0584: Empty tag set is comparable to everything with same prefix |
| TEST585 | tagged-urn/tagged-urn-go | go | `Test0585_StringVariants` | tagged_urn_test.go:1954 | TEST0585: String variants of IsEquivalent and IsComparable |
| TEST586 | tagged-urn/tagged-urn-go | go | `Test0586_SpecialValues` | tagged_urn_test.go:1971 | TEST0586: Special values (*, !, ?) with IsEquivalent and IsComparable |
| TEST587 | tagged-urn/tagged-urn-go | go | `Test0587_BuilderFluentAPI` | tagged_urn_test.go:2026 | TEST0587: Builder fluent API for tag manipulation |
| TEST588 | tagged-urn/tagged-urn-go | go | `Test0588_BuilderCustomTags` | tagged_urn_test.go:2048 | TEST0588: Builder with custom tags |
| TEST589 | tagged-urn/tagged-urn-go | go | `Test0589_BuilderTagOverrides` | tagged_urn_test.go:2065 | TEST0589: Builder tag overrides |
| TEST590 | tagged-urn/tagged-urn-go | go | `Test0590_BuilderEmptyBuild` | tagged_urn_test.go:2079 | TEST0590: Builder empty build returns error |
| TEST591 | tagged-urn/tagged-urn-go | go | `Test0591_BuilderSingleTag` | tagged_urn_test.go:2085 | TEST0591: Builder with single tag |
| TEST592 | tagged-urn/tagged-urn-go | go | `Test0592_BuilderComplex` | tagged_urn_test.go:2097 | TEST0592: Builder with complex multi-tag URN |
| TEST593 | tagged-urn/tagged-urn-go | go | `Test0593_BuilderWildcards` | tagged_urn_test.go:2123 | TEST0593: Builder with wildcards |
| TEST594 | tagged-urn/tagged-urn-go | go | `Test0594_BuilderCustomPrefix` | tagged_urn_test.go:2141 | TEST0594: Builder with custom prefix |
| TEST595 | tagged-urn/tagged-urn-go | go | `Test0595_BuilderMatchingWithBuiltUrn` | tagged_urn_test.go:2150 | TEST0595: Builder matching with built URN |
| TEST599 | tagged-urn/tagged-urn-go | go | `Test0599_EveryRowOfTheModelsTable` | formal_conformance_test.go:21 | TEST0599: every row of the proved model's table. The rules are proved in ../formal (Lean); this is what ties them to this mirror: every row of ../formal/conformance.json (written by the model, `lake exe conformance`) is parsed by this parser and must get the model's verdict — for the guarantee (ConformsTo), the possibility (Meets), and the complete reading of the instance (Satisfies, MaySatisfy) — and every set of URNs in it must get the model's bound (LeastUpperBound). The same table runs in every mirror. |
| TEST600 | tagged-urn/tagged-urn-go | go | `Test0600_EveryModelFunctionCarriesAProvedClaim` | formal_assurance_test.go:16 | TEST0600: every function of the proved model this mirror calls carries a proved claim. The model's package carries what is proved of each function it exports (its assurance document, generated from ../formal): each one decides, equals or keeps what its claim says, and none rests on an assumption about the host — the model needs none. |
| TEST6752 | tagged-urn/tagged-urn-go | go | `Test6752_QualifierValueAlias` | tagged_urn_test.go:2232 | TEST6752: An unquoted value that begins with ? or ! is that qualifier (x=?v is x?=v, x=!v is x!=v); a quoted one is literal |
| TEST6753 | tagged-urn/tagged-urn-go | go | `Test6753_PrefixAndKeyAreIdentifiers` | tagged_urn_test.go:2256 | TEST6753: The prefix and every key are identifiers (an ASCII letter, then ASCII letters, digits and -), lowered, in parsing and in every constructor |
| TEST6754 | tagged-urn/tagged-urn-go | go | `Test6754_EveryValueReadsBack` | tagged_urn_test.go:2303 | TEST6754: Every value a URN holds prints so that it reads back as itself |
| TEST6755 | tagged-urn/tagged-urn-go | go | `Test6755_UnquotedValueTakesAnyNonSeparator` | tagged_urn_test.go:2319 | TEST6755: An unquoted value takes any character but ; = \| " \ and whitespace |
| TEST6756 | tagged-urn/tagged-urn-go | go | `Test6756_QuotedValueIsLiteral` | tagged_urn_test.go:2364 | TEST6756: A quoted value is the literal value: a quoted *, ? or ! is never a sigil, and a quoted ?=v is never a qualifier |
| TEST7210 | tagged-urn/tagged-urn-go | go | `Test7210_AdmitsAbsenceByForm` | tagged_urn_test.go:2518 | TEST7210: A written tag lets its key be absent exactly when it is !k, ?k or k?=v; a key the URN does not mention says nothing of it, so it allows absence too. |
| TEST7223 | tagged-urn/tagged-urn-go | go | `Test7223_UrnReadBackFromItsHandle` | tagged_urn_test.go:2426 | TEST7223: A URN read back from its model handle is the URN: its prefix and every tag, each form and a quoted value included. |
| TEST7224 | tagged-urn/tagged-urn-go | go | `Test7224_SetFormsParseAndPrint` | tagged_urn_test.go:2439 | TEST7224: Each set form parses to the set it writes and prints canonically — values once, in increasing order, `!` last — reading back as itself; the qualifier aliases write the same sets. |
| TEST7225 | tagged-urn/tagged-urn-go | go | `Test7225_SetFormsRefused` | tagged_urn_test.go:2465 | TEST7225: A set of values refuses a value given twice, an empty member, a bare sigil or qualifier among its values, and `!` under a qualifier; a literal `\|` is quoted. |
| TEST7226 | tagged-urn/tagged-urn-go | go | `Test7226_BoundIsExactPerKey` | tagged_urn_test.go:2485 | TEST7226: The bound of several URNs is exact per key: png and jpeg are bound by ext=jpeg\|png, a value and its absence by ext=v\|!, and a value and any value by ext. |
| TEST7227 | tagged-urn/tagged-urn-go | go | `Test7227_SetScores` | tagged_urn_test.go:2504 | TEST7227: A set scores by what it allows — two or more values 3, absence and some values 1 — and narrowing never lowers a score, though two on one chain can tie. |
| TEST7241 | tagged-urn/tagged-urn-go | go | `Test7241_UrnsAreOrderedByTheirParts` | tagged_urn_test.go:2398 | TEST7241: URNs are ordered by their parts, never their text: the prefix, then each tag in key order by key, then by its constraint's form (unconstrained, optionalNot, present, presentNot, exact, absent), then by its value |
| TEST7427 | tagged-urn/tagged-urn-go | go | `Test7427_UnquotedValueLoweredByUnicode` | tagged_urn_test.go:2339 | TEST7427: An unquoted value is lowered by Unicode case mapping, every letter with a lowercase form, and a value lowering would change prints quoted |
| TEST8700 | tagged-urn/tagged-urn-go | go | `Test8700_InvalidTaggedUrn` | tagged_urn_test.go:151 | TEST8700: Invalid tagged urn |
| TEST8702 | tagged-urn/tagged-urn-go | go | `Test8702_InvalidCharacters` | tagged_urn_test.go:160 | TEST8702: Invalid characters |
| TEST8703 | tagged-urn/tagged-urn-go | go | `Test8703_ConvenienceMethods` | tagged_urn_test.go:321 | TEST8703: Convenience methods |
| TEST8704 | tagged-urn/tagged-urn-go | go | `Test8704_WithTag` | tagged_urn_test.go:358 | TEST8704: With tag |
| TEST8705 | tagged-urn/tagged-urn-go | go | `Test8705_WithoutTag` | tagged_urn_test.go:372 | TEST8705: Without tag |
| TEST8708 | tagged-urn/tagged-urn-go | go | `Test8708_Equality` | tagged_urn_test.go:442 | TEST8708: Equality |
| TEST8709 | tagged-urn/tagged-urn-go | go | `Test8709_EqualityDifferentPrefix` | tagged_urn_test.go:457 | TEST8709: Equality different prefix |
| TEST8711 | tagged-urn/tagged-urn-go | go | `Test8711_UrnMatcherPrefixMismatch` | tagged_urn_test.go:497 | TEST8711: Urn matcher prefix mismatch |
| TEST8712 | tagged-urn/tagged-urn-go | go | `Test8712_JSONSerialization` | tagged_urn_test.go:514 | TEST8712: J s o n serialization |
| TEST8713 | tagged-urn/tagged-urn-go | go | `Test8713_JSONSerializationWithCustomPrefix` | tagged_urn_test.go:529 | TEST8713: J s o n serialization with custom prefix |

