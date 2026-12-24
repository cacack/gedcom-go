# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [3.29.0](https://github.com/cacack/gedcom-go/compare/v3.28.0...v3.29.0) (2026-12-24)


### Features

* **decoder:** add DecodeOptions.MaxValues to bound typed values ([0a1afae](https://github.com/cacack/gedcom-go/commit/0a1afae9bec6303d5f381193d46be3300b4b09fd))
* **decoder:** apply MaxValues to each record of DecodeStream ([736b4b3](https://github.com/cacack/gedcom-go/commit/736b4b30148ea09e73afe037872afe7b1f4de7e2))
* **validator:** report records the rest of the file cannot reach ([947841e](https://github.com/cacack/gedcom-go/commit/947841e96d7f00f24af1218dc45c39c73772aa26))
* **validator:** rule out duplicate pairs linked as ancestor and descendant ([22b9c98](https://github.com/cacack/gedcom-go/commit/22b9c982b0a7166bc5a708f7688e74a13d30612c)), refs [#1169](https://github.com/cacack/gedcom-go/issues/1169)
* **validator:** run single-record and header checks in streaming ([82cff06](https://github.com/cacack/gedcom-go/commit/82cff063e0a9a5595cc5a70e67f2532f7b5571e1))


### Bug Fixes

* **validator:** check 7.0 NAME, LATI, LONG and SCHMA.TAG payloads ([cc4a0d1](https://github.com/cacack/gedcom-go/commit/cc4a0d180f0bfdf4db973c7e40a96a9429b9a384))
* **validator:** count name, event and attribute citations as sourced ([ad18114](https://github.com/cacack/gedcom-go/commit/ad181146172e939502a91adaf9266b161984a88c)), refs [#1168](https://github.com/cacack/gedcom-go/issues/1168)
* **validator:** follow typed pointers; skip graph below strict ([77982ca](https://github.com/cacack/gedcom-go/commit/77982ca174f8c063a02e33270a893beb550e71c6))
* **validator:** split payloadValid to clear gocyclo ([7515ecb](https://github.com/cacack/gedcom-go/commit/7515ecb3f4d741c2927b30774ce75379d7ca4f75))

## [3.28.0](https://github.com/cacack/gedcom-go/compare/v3.27.0...v3.28.0) (2026-12-23)


### Features

* **decoder:** add DecodeStream, a lenient streaming decode ([05cd079](https://github.com/cacack/gedcom-go/commit/05cd079d1ea67280435e9525baa09d404dfefcf4))
* **validator:** opt-in cross-record checks in StreamingValidator ([a00ea4c](https://github.com/cacack/gedcom-go/commit/a00ea4c3a2b19380bc06f287af313f8f5cf079d3))


### Bug Fixes

* **decoder:** bound DecodeStream's held parse errors and diagnostics ([0e97730](https://github.com/cacack/gedcom-go/commit/0e9773015fe4a3f017c38b84c73225b690ca1fbf))
* **decoder:** hold one error per block in strict DecodeStream ([a475243](https://github.com/cacack/gedcom-go/commit/a4752439d67bdc44b2eaeba5b195d8a9bf33c65b))
* **validator:** report a 7.0 FORM or MIME that is not a media type ([36b5415](https://github.com/cacack/gedcom-go/commit/36b5415047109cd1bfead590e323c7a2505856be))
* **validator:** shrink the cross-record summaries in StreamingValidator ([8b3cd1a](https://github.com/cacack/gedcom-go/commit/8b3cd1a93765a49aaeb4108aa1e39c5f4db79ab4)), refs [#1149](https://github.com/cacack/gedcom-go/issues/1149)

## [3.27.0](https://github.com/cacack/gedcom-go/compare/v3.26.0...v3.27.0) (2026-12-05)


### Features

* **decoder:** keep extension subtags under a citation's EVEN, TEXT and ADDR ([2b20ed8](https://github.com/cacack/gedcom-go/commit/2b20ed8f1aa839d27f3e819cb6f724a928f7e688)), closes [#1081](https://github.com/cacack/gedcom-go/issues/1081)
* **decoder:** keep extension subtags under comparable substructures ([beb824e](https://github.com/cacack/gedcom-go/commit/beb824e7ec67efbe774e7d8b9724c89043827f3f)), closes [#1111](https://github.com/cacack/gedcom-go/issues/1111)
* **decoder:** keep extension subtags under string-held substructures ([aac46f7](https://github.com/cacack/gedcom-go/commit/aac46f7e0dfa8009c1ab4829ea5dd98ef8eb9f2b)), closes [#1110](https://github.com/cacack/gedcom-go/issues/1110)
* **decoder:** keep extension subtags under substructures that hold none ([28e4d8e](https://github.com/cacack/gedcom-go/commit/28e4d8ea4c1df2ec132e1548c5ff072bf6891b94)), closes [#1105](https://github.com/cacack/gedcom-go/issues/1105)
* **decoder:** type a 5.x citation's TEXT and a 5.5 BLOB ([38db012](https://github.com/cacack/gedcom-go/commit/38db012a3da41f4fac945c124fd5c302aa5c414c)), closes [#1112](https://github.com/cacack/gedcom-go/issues/1112)
* **validator:** report citation TextTags longer than Text ([1de4d11](https://github.com/cacack/gedcom-go/commit/1de4d11e73954a125bc3b206793df88cc21de658)), closes [#1106](https://github.com/cacack/gedcom-go/issues/1106)


### Bug Fixes

* **converter:** clear and report a typed Blob dropped on upgrade to 7.0 ([bac0142](https://github.com/cacack/gedcom-go/commit/bac0142631d43a309b2ca0c33bcaaa5255c1f889)), closes [#1112](https://github.com/cacack/gedcom-go/issues/1112)
* **converter:** fix or report 5.5.1 -&gt; 5.5 grammar errors the spec sweep found ([67b8c75](https://github.com/cacack/gedcom-go/commit/67b8c753545ce3bc04a770ff6b9da8fa2d52673b)), closes [#1092](https://github.com/cacack/gedcom-go/issues/1092)
* **converter:** fix or report 7.0 -&gt; 5.x grammar errors the spec sweep found ([3bf71c6](https://github.com/cacack/gedcom-go/commit/3bf71c636d39d3b8dfe9d210d26bb1e2b4ad0b5c)), closes [#1094](https://github.com/cacack/gedcom-go/issues/1094)
* **converter:** hold 5.5 upgrades to the 5.5.1 and 7.0 grammars ([d321c47](https://github.com/cacack/gedcom-go/commit/d321c476246eff859c9f584c0c6089ededb6194d)), closes [#1091](https://github.com/cacack/gedcom-go/issues/1091)
* **converter:** keep a 5.x enum value outside its closed set on upgrade to 7.0 ([0779ff5](https://github.com/cacack/gedcom-go/commit/0779ff5e041db193cf7d727a49f9c9bc717e93bc)), closes [#1096](https://github.com/cacack/gedcom-go/issues/1096)
* **converter:** keep a lowercase PEDI or MEDI other across a 7.0 round trip ([fa6027a](https://github.com/cacack/gedcom-go/commit/fa6027aac463af8da29a2edc7069883ea756208d)), closes [#1096](https://github.com/cacack/gedcom-go/issues/1096)
* **converter:** read a citation's payload form on 5.5.1 -&gt; 5.5 only ([870a1e3](https://github.com/cacack/gedcom-go/commit/870a1e335ee546282b6bfca66852e9339cca6202)), closes [#1092](https://github.com/cacack/gedcom-go/issues/1092)
* **converter:** report a typed EVEN, FACT or IDNO with no TYPE on 7.0 upgrade ([31baa70](https://github.com/cacack/gedcom-go/commit/31baa70125c85ecd0eca63e448c1fc31257ce10e)), closes [#1093](https://github.com/cacack/gedcom-go/issues/1093)
* **converter:** report EVEN, FACT and IDNO left without a TYPE in 7.0 ([f0ad6c3](https://github.com/cacack/gedcom-go/commit/f0ad6c337aee253325fe5e3adf9b085ac98dddcc)), closes [#1093](https://github.com/cacack/gedcom-go/issues/1093)
* **converter:** restore an identifier EXID that carries extensions on a 7.0 downgrade ([1413899](https://github.com/cacack/gedcom-go/commit/14138991e140cc083a351f77b3bbe98e7a855b7a)), closes [#1089](https://github.com/cacack/gedcom-go/issues/1089)
* **converter:** rewrite calendar escapes at every typed date location ([b828a85](https://github.com/cacack/gedcom-go/commit/b828a852fa0476ac2cf7044960847b9501871db2)), closes [#1086](https://github.com/cacack/gedcom-go/issues/1086)
* **decoder:** fold CONT/CONC into every typed free-text field ([dd86dac](https://github.com/cacack/gedcom-go/commit/dd86dacbaea50aed3ed09f1f4f6cefa970bd0604)), closes [#1080](https://github.com/cacack/gedcom-go/issues/1080)
* **decoder:** keep every _APID on a repeated-_APID source citation ([2fad96e](https://github.com/cacack/gedcom-go/commit/2fad96ef2eb170c1716583a7fc0d8f49f7686a71)), closes [#1101](https://github.com/cacack/gedcom-go/issues/1101)
* **encoder:** drop GEDC.FORM from a header retargeted to 7.0 ([a1c8bdf](https://github.com/cacack/gedcom-go/commit/a1c8bdfe07f9ced18d7cb4da1345075695d0d176)), closes [#1089](https://github.com/cacack/gedcom-go/issues/1089)
* **encoder:** keep a padded surname from the NAME value on the typed write path ([c519d7c](https://github.com/cacack/gedcom-go/commit/c519d7cacb2834f58043a7e7ee2b003be2f7bfca)), closes [#1095](https://github.com/cacack/gedcom-go/issues/1095)
* **encoder:** return ErrNoWriter from a zero-value StreamEncoder ([d1a7375](https://github.com/cacack/gedcom-go/commit/d1a7375d4187154af955a054132f87e84b5317c4)), closes [#1082](https://github.com/cacack/gedcom-go/issues/1082)
* **encoder:** write a 5.5 inline link's FILE extension subtags ([1ccf8b3](https://github.com/cacack/gedcom-go/commit/1ccf8b319e80ca8506924920ae54425fa7ec153b)), closes [#1105](https://github.com/cacack/gedcom-go/issues/1105)
* **gedcom:** check NOTE record citations in RequiresGEDCOM7 ([5287a61](https://github.com/cacack/gedcom-go/commit/5287a613a55dcb3d823c7084222a8b8e2dea3ae9)), closes [#1084](https://github.com/cacack/gedcom-go/issues/1084)
* **gedcom:** drop whole extension blocks from record-level tag copies in Subset ([9d59951](https://github.com/cacack/gedcom-go/commit/9d5995124b9f2dbad6547999db1faa6cf9874a64)), closes [#1081](https://github.com/cacack/gedcom-go/issues/1081)
* **gedcom:** order an invalid-day date consistently across calendars ([262b6ad](https://github.com/cacack/gedcom-go/commit/262b6adf779bb8aa509122fbf3bdf88058acb383)), closes [#1088](https://github.com/cacack/gedcom-go/issues/1088)
* **gedcom:** read a dual date in New Style in Date.ToTime ([48becb2](https://github.com/cacack/gedcom-go/commit/48becb2a108603d6938e9e47169fd7226c38ec34)), closes [#1085](https://github.com/cacack/gedcom-go/issues/1085)
* **gedcom:** reject a month-only Hebrew ADS date in a common year ([9a96f11](https://github.com/cacack/gedcom-go/commit/9a96f11c913ad00b578db0d8a34388536321c395)), closes [#1107](https://github.com/cacack/gedcom-go/issues/1107)
* **parser:** report ErrNoReader from readers with no reader ([ee06566](https://github.com/cacack/gedcom-go/commit/ee065666e66f9faf1d16ab1201d3cc02842ffcbc)), closes [#1082](https://github.com/cacack/gedcom-go/issues/1082)
* **parser:** skip a leading UTF-8 BOM in Parse and ParseWithOptions ([4fb5091](https://github.com/cacack/gedcom-go/commit/4fb5091286c9afe35982414af746d41660dee328)), closes [#1083](https://github.com/cacack/gedcom-go/issues/1083)
* **validator:** check CHILD_BEFORE_PARENT against birth parents only ([95e073c](https://github.com/cacack/gedcom-go/commit/95e073c4a41e4e5723f503553775b78cea41686a)), closes [#1087](https://github.com/cacack/gedcom-go/issues/1087)
* **validator:** make zero-value TagRegistry and DuplicatePair safe ([babe505](https://github.com/cacack/gedcom-go/commit/babe5056f6982c06e3b8b69ed8ce46ae97b0610e)), closes [#1082](https://github.com/cacack/gedcom-go/issues/1082)

## [3.26.0](https://github.com/cacack/gedcom-go/compare/v3.25.0...v3.26.0) (2026-12-03)


### Features

* **converter:** carry FONE/ROMN with a language TYPE to 7.0 as TRAN ([a90e688](https://github.com/cacack/gedcom-go/commit/a90e6887b514e8ddaedebdec2d64a27b5947154b)), closes [#1042](https://github.com/cacack/gedcom-go/issues/1042)
* **converter:** map AFN, RFN and RIN EXIDs back on a 7.0 downgrade ([5c47c59](https://github.com/cacack/gedcom-go/commit/5c47c59735c4fca64149a525b180c17f5a74dd52)), closes [#1041](https://github.com/cacack/gedcom-go/issues/1041)
* **converter:** report each removed structure with its lines ([7461391](https://github.com/cacack/gedcom-go/commit/74613918825f83d1b6a3129c54a82e85f556ae26)), closes [#1043](https://github.com/cacack/gedcom-go/issues/1043)
* **decoder:** read a 7.0 SNOTE @VOID@ as a void note pointer ([90a7a78](https://github.com/cacack/gedcom-go/commit/90a7a78f7a4a882f953f294a27f10aa57ada3a36)), closes [#1019](https://github.com/cacack/gedcom-go/issues/1019)
* **decoder:** type a child link's FAMC.STAT ([4e8599c](https://github.com/cacack/gedcom-go/commit/4e8599c931af38ca8ebb8158b12db3d0160b46f3)), closes [#1066](https://github.com/cacack/gedcom-go/issues/1066)
* **decoder:** type a family event written on an individual ([b1ae214](https://github.com/cacack/gedcom-go/commit/b1ae21442ca696c5a10fddf8ccff100003b1189f)), closes [#1020](https://github.com/cacack/gedcom-go/issues/1020)
* **decoder:** type a family's 7.0 ASSO ([c37ba22](https://github.com/cacack/gedcom-go/commit/c37ba22bac32537302dff2c9ebd65f789f3d5aa2)), closes [#1066](https://github.com/cacack/gedcom-go/issues/1066)
* **decoder:** type a family's inline-note details and inline-note SOUR ([56e839f](https://github.com/cacack/gedcom-go/commit/56e839fb994446ab656c6fc122dbe23a89586f3e)), closes [#1066](https://github.com/cacack/gedcom-go/issues/1066)
* **decoder:** type a submitter's FAX, WWW and OBJE ([9d61369](https://github.com/cacack/gedcom-go/commit/9d6136916f6b4408a200930a8458a4546821d314)), closes [#1066](https://github.com/cacack/gedcom-go/issues/1066)
* **decoder:** type an individual's ALIA, ANCI and DESI ([fe79a36](https://github.com/cacack/gedcom-go/commit/fe79a36c5b30ff2541c754a2b2eb1017c22a2a4b)), closes [#1066](https://github.com/cacack/gedcom-go/issues/1066)
* **decoder:** type inline-note MIME, LANG, TRAN and SOUR under every owner ([5ea78a4](https://github.com/cacack/gedcom-go/commit/5ea78a41452fa22e307521caa787c5c8da24986d)), closes [#1076](https://github.com/cacack/gedcom-go/issues/1076)
* **decoder:** type LDS ordinance SOUR and the 7.0 INIL ordinance ([398e895](https://github.com/cacack/gedcom-go/commit/398e8953a520abae70ba6a37ae21f376b6862937)), closes [#1066](https://github.com/cacack/gedcom-go/issues/1066)
* **decoder:** type place LANG, TRAN, FONE and ROMN, and DATE and SDATE TIME ([95466a1](https://github.com/cacack/gedcom-go/commit/95466a169e9ace8fbfb2731b6c6665a899e7a8ad)), closes [#1021](https://github.com/cacack/gedcom-go/issues/1021)
* deprecate duplicate parser iterators and validator pattern variables ([8c9d52a](https://github.com/cacack/gedcom-go/commit/8c9d52a0751b913bc3953661f497eb50d47a416b)), closes [#1048](https://github.com/cacack/gedcom-go/issues/1048)
* **encoder:** name the reordered record in SyncTags' reorder error ([7665d98](https://github.com/cacack/gedcom-go/commit/7665d9869c68c01870cd315ad517265ff8557e69)), closes [#1058](https://github.com/cacack/gedcom-go/issues/1058)
* **gedzip:** bound entry name length with ReadOptions.MaxNameBytes ([cd9fc1e](https://github.com/cacack/gedcom-go/commit/cd9fc1e060bbc6e3b75084670883b55a031764f6)), closes [#1053](https://github.com/cacack/gedcom-go/issues/1053)
* **merge:** add Context variants of the repeated event and name folds ([9aacb17](https://github.com/cacack/gedcom-go/commit/9aacb1748cc55a3ef4bd4884230afd02d4b5515b)), closes [#1071](https://github.com/cacack/gedcom-go/issues/1071)
* **merge:** keep a dangling doc1 pointer dangling under Combine ([d6e377e](https://github.com/cacack/gedcom-go/commit/d6e377e4a17b8d6d0e38e4335e27cf9b2a79f665)), closes [#1036](https://github.com/cacack/gedcom-go/issues/1036)
* **merge:** list pointers a record merge leaves naming keep itself ([04e68bb](https://github.com/cacack/gedcom-go/commit/04e68bb3a7a47a763cffa3534bfe4396fbed72e3)), closes [#1040](https://github.com/cacack/gedcom-go/issues/1040)
* **merge:** union both documents' SCHMA tag mappings under Combine ([dcf8ab9](https://github.com/cacack/gedcom-go/commit/dcf8ab9695b7fb0d0c3839a35de1cd23ba392268)), closes [#1037](https://github.com/cacack/gedcom-go/issues/1037)
* record the 0 HEAD line in Header.LineNumber ([179993f](https://github.com/cacack/gedcom-go/commit/179993fee08c3f084767431066e2f7b19626a88a)), closes [#1029](https://github.com/cacack/gedcom-go/issues/1029)
* **validator:** report burial, christening, marriage and birth out of order, and ancestry cycles ([c5852c5](https://github.com/cacack/gedcom-go/commit/c5852c511ff9de57ff7c8e8df42689a92247b24e)), closes [#1030](https://github.com/cacack/gedcom-go/issues/1030)


### Bug Fixes

* **converter:** clear typed TIME, place LANG and TRAN on a 7.0 downgrade ([8468317](https://github.com/cacack/gedcom-go/commit/8468317991e08e1f17e018014925bded3695baa2)), closes [#1021](https://github.com/cacack/gedcom-go/issues/1021)
* **converter:** close the gaps in the Dropped note contract ([e5f85b8](https://github.com/cacack/gedcom-go/commit/e5f85b8a1e8aedfdcb0d2de95934fe7bec095d5c)), closes [#1043](https://github.com/cacack/gedcom-go/issues/1043)
* **converter:** convert or report 5.5.1 structures left invalid in 7.0 ([9ce00b2](https://github.com/cacack/gedcom-go/commit/9ce00b21e1c51dc3876fea41e69a584159815637)), closes [#1045](https://github.com/cacack/gedcom-go/issues/1045)
* **converter:** convert or report 7.0 structures invalid in 5.5.1 ([9fae5bd](https://github.com/cacack/gedcom-go/commit/9fae5bdf084eeb497dabeafcb8c637cace4df120)), closes [#1044](https://github.com/cacack/gedcom-go/issues/1044)
* **converter:** drop a 7.0 MEDI OTHER on a downgrade to 5.x ([864d2d2](https://github.com/cacack/gedcom-go/commit/864d2d23a164fd5723ec9bf61131405f4a6f961a)), closes [#1074](https://github.com/cacack/gedcom-go/issues/1074)
* **converter:** hold 7.0 -&gt; 5.5 output to the 5.5 grammar ([b4ee199](https://github.com/cacack/gedcom-go/commit/b4ee199d36db15c8f7c72178cb61285ae486a4c1)), closes [#1075](https://github.com/cacack/gedcom-go/issues/1075)
* **converter:** keep a padded 5.x NOTE pointer's link on upgrade to 7.0 ([b19c484](https://github.com/cacack/gedcom-go/commit/b19c484b26fb5c508373345a5aa9e58c1266c785)), closes [#1022](https://github.com/cacack/gedcom-go/issues/1022)
* **converter:** list each name-variation record once without a linear scan ([0093c8c](https://github.com/cacack/gedcom-go/commit/0093c8ce52b5eacf4151b01cfa6ae38a66623d84)), closes [#1042](https://github.com/cacack/gedcom-go/issues/1042)
* **converter:** map at most one AFN, RFN or RIN per record on a downgrade ([daeae09](https://github.com/cacack/gedcom-go/commit/daeae09bec10955ec25c3147c3d4052900d81e28)), closes [#1041](https://github.com/cacack/gedcom-go/issues/1041)
* **converter:** map typed AFN, RFN and RIN ExternalIDs on a 7.0 downgrade ([4ba7888](https://github.com/cacack/gedcom-go/commit/4ba7888c7b5463e28d0e11f168291f57b7241bf9)), closes [#1069](https://github.com/cacack/gedcom-go/issues/1069)
* **converter:** materialize typed identifier records in linear time ([844d953](https://github.com/cacack/gedcom-go/commit/844d953160d19786e11bd1dfecb63c19d725ebe3)), closes [#1069](https://github.com/cacack/gedcom-go/issues/1069)
* **converter:** report kept 5.5.1 tags as preserved on a 5.5 downgrade ([5856cd5](https://github.com/cacack/gedcom-go/commit/5856cd5be36ed7bac89ac8d6637b1c3bbd812187)), closes [#1070](https://github.com/cacack/gedcom-go/issues/1070)
* **converter:** restore an empty REPO from REPO @VOID@ on a 7.0 downgrade ([af50690](https://github.com/cacack/gedcom-go/commit/af5069095bc73e5e96f6b50d986fdb76c8d34f31)), closes [#1045](https://github.com/cacack/gedcom-go/issues/1045)
* **converter:** rewrite a record's lines in one pass ([35b67f1](https://github.com/cacack/gedcom-go/commit/35b67f1717a6df2b57a9597adeb2746324f9a1fa)), closes [#1051](https://github.com/cacack/gedcom-go/issues/1051)
* **converter:** treat a 7.0 extension enumeration value as valid on downgrade ([64b6ea6](https://github.com/cacack/gedcom-go/commit/64b6ea6257c96bc8c062df41413c81e58b88bbdb)), closes [#1074](https://github.com/cacack/gedcom-go/issues/1074)
* **decoder:** read a 7.0 NOTE with leading whitespace as text ([76b1526](https://github.com/cacack/gedcom-go/commit/76b15261e9e104263f50881a14c82424f81607c4)), closes [#1022](https://github.com/cacack/gedcom-go/issues/1022)
* **decoder:** report a buffered overlong fragment line as Decode does ([fa11cee](https://github.com/cacack/gedcom-go/commit/fa11cee4a6b3694111a8a215b9f938bdfa2e948d)), closes [#1054](https://github.com/cacack/gedcom-go/issues/1054)
* **decoder:** stop DecodeRecords and DecodeHeader at the line limit ([9a20c84](https://github.com/cacack/gedcom-go/commit/9a20c8479d9068a89b77fe117e0b8975980d51b6)), closes [#1054](https://github.com/cacack/gedcom-go/issues/1054)
* **encoder:** double a 5.x escape sequence followed by whitespace alone ([41e3917](https://github.com/cacack/gedcom-go/commit/41e39178e9da05dc67f25c380b1d34884ba4e023)), closes [#1022](https://github.com/cacack/gedcom-go/issues/1022)
* **encoder:** keep tabs and other whitespace off a CONC cut ([027f2c6](https://github.com/cacack/gedcom-go/commit/027f2c610b6e18882267a94834b1f0dcd8550a17)), closes [#1023](https://github.com/cacack/gedcom-go/issues/1023)
* **encoder:** read the SyncTags baseline under the document's guessed version ([0db06e4](https://github.com/cacack/gedcom-go/commit/0db06e4357bc10cacffd1ad7ee638baee2d5c88c)), closes [#1018](https://github.com/cacack/gedcom-go/issues/1018)
* **encoder:** tie SyncTags spelling aliases to the decoder's reads ([232cfa8](https://github.com/cacack/gedcom-go/commit/232cfa8c0d8f6758b7746cd85998c0d9d1d0c035)), closes [#1059](https://github.com/cacack/gedcom-go/issues/1059)
* **gedcom:** diff documents in time linear in their size ([eb7220f](https://github.com/cacack/gedcom-go/commit/eb7220fdf00e486f26f4ef13a5ecde37488baf61)), closes [#1052](https://github.com/cacack/gedcom-go/issues/1052)
* **gedcom:** ignore a calendar escape named in an INT phrase ([b994a2a](https://github.com/cacack/gedcom-go/commit/b994a2a11e5e0d12a68d157d41b625ceac160f89)), closes [#1032](https://github.com/cacack/gedcom-go/issues/1032)
* **gedzip:** build Reader.FS in time linear in name length ([33ab84b](https://github.com/cacack/gedcom-go/commit/33ab84bf85c79ccb608f525680d56b333c1c01e0)), closes [#1053](https://github.com/cacack/gedcom-go/issues/1053)
* keep Citations and the reciprocity checks linear in one record's links ([f8426b3](https://github.com/cacack/gedcom-go/commit/f8426b3aecbd4eb70688425aa6c33ea5c62ecd36)), closes [#1055](https://github.com/cacack/gedcom-go/issues/1055)
* match file-structure findings in WithoutDiagnosed and keep MISSING_SUBM on Version ([9916423](https://github.com/cacack/gedcom-go/commit/991642314288d1350279acd11297a507d0496683)), closes [#1027](https://github.com/cacack/gedcom-go/issues/1027)
* **merge:** check the record merge context per substructure ([ba1fd3c](https://github.com/cacack/gedcom-go/commit/ba1fd3c428702da7cbf77ff4dd2e85152cdb80bc)), closes [#1051](https://github.com/cacack/gedcom-go/issues/1051)
* **merge:** hold a folded line only with its whole continued value ([634bb56](https://github.com/cacack/gedcom-go/commit/634bb56846ec2d049ce5f9face5f7d74059bc25f)), closes [#1034](https://github.com/cacack/gedcom-go/issues/1034)
* **merge:** hold a record without an XRef once when zipping ([b0468b3](https://github.com/cacack/gedcom-go/commit/b0468b36caea3393dcaa34429e8e57f267065fa7)), closes [#1038](https://github.com/cacack/gedcom-go/issues/1038)
* **merge:** keep Combine's typed model in step with its raw lines ([90ab6f9](https://github.com/cacack/gedcom-go/commit/90ab6f9bec8ead2c7076ef9c9b6bab20d8df261a)), closes [#1039](https://github.com/cacack/gedcom-go/issues/1039)
* **merge:** make the combined raw SCHMA agree with the unioned Schema ([d847e9c](https://github.com/cacack/gedcom-go/commit/d847e9c6e2c4f4cf52162cbcc74616177d8fd3fa)), closes [#1037](https://github.com/cacack/gedcom-go/issues/1037)
* **merge:** name the zip's built-in-code check for what it detects ([fb69a03](https://github.com/cacack/gedcom-go/commit/fb69a03ff4addc19c265e2117134e835ece9cde7)), closes [#1035](https://github.com/cacack/gedcom-go/issues/1035)
* **merge:** report each doc2 SCHMA line Combine does not carry ([787b216](https://github.com/cacack/gedcom-go/commit/787b216e5c9bdf5dee62dd6703edc94831a88e75)), closes [#1068](https://github.com/cacack/gedcom-go/issues/1068)
* **merge:** zip a record a bounded subset left with no lines ([82011b3](https://github.com/cacack/gedcom-go/commit/82011b3b16d199e3079bfc1553d7f47616b5b01b)), closes [#1035](https://github.com/cacack/gedcom-go/issues/1035)
* **merge:** zip a shared record in time linear in its size ([67c63b0](https://github.com/cacack/gedcom-go/commit/67c63b05e35f7d7448efe970c40292827528c675)), closes [#1051](https://github.com/cacack/gedcom-go/issues/1051)
* **parser:** fail LazyParser reads of a non-UTF-8 line with ErrNotUTF8 ([2f6b8a3](https://github.com/cacack/gedcom-go/commit/2f6b8a3539ea8491b0654b11bea7cf487b6f76f9)), closes [#1025](https://github.com/cacack/gedcom-go/issues/1025)
* report truncated, headerless and doubled-header files ([c2383ba](https://github.com/cacack/gedcom-go/commit/c2383ba4c1e0fea5ba0083e9edd0da4a4f33382a)), closes [#1027](https://github.com/cacack/gedcom-go/issues/1027)
* **validator:** accept a space after a 5.x AGE bound ([7bfc65f](https://github.com/cacack/gedcom-go/commit/7bfc65f8dd5c03af5bfd63fb4aeaf0ef061ea7eb)), closes [#1031](https://github.com/cacack/gedcom-go/issues/1031)
* **validator:** allow FTM's _DEST directly under INDI in the Ancestry registry ([04782d5](https://github.com/cacack/gedcom-go/commit/04782d5449f5ea6d2a30291f25f389f090d3d6fc)), closes [#1077](https://github.com/cacack/gedcom-go/issues/1077)
* **validator:** check the DATE of a negative assertion of an extension type ([51dbc4a](https://github.com/cacack/gedcom-go/commit/51dbc4a301d5b077324180f45cd64bb567b0aa00)), closes [#1026](https://github.com/cacack/gedcom-go/issues/1026)
* **validator:** give date-logic issues and MISSING_SUBM a line number ([916920e](https://github.com/cacack/gedcom-go/commit/916920ef0c42d731f30ead2526fa6acc032cb6e4)), closes [#1029](https://github.com/cacack/gedcom-go/issues/1029)
* **validator:** index pointer lines once per record ([6fa7eb1](https://github.com/cacack/gedcom-go/commit/6fa7eb18d3f5096ece223c02431ee98749795135)), closes [#1028](https://github.com/cacack/gedcom-go/issues/1028)
* **validator:** make the streaming validator report what ValidateAll reports ([156c896](https://github.com/cacack/gedcom-go/commit/156c89612079aa3a3de3e7c1adccfae69ebc59b6)), closes [#1028](https://github.com/cacack/gedcom-go/issues/1028)
* **validator:** make the zero-value StreamingValidator usable ([0135e1b](https://github.com/cacack/gedcom-go/commit/0135e1b312b0e6890076f800f0b193319965e8f6)), closes [#1047](https://github.com/cacack/gedcom-go/issues/1047)
* **validator:** skip DATE lines inside extension records and structures ([28bc6dd](https://github.com/cacack/gedcom-go/commit/28bc6dd95cff2f9186ad04b6239c4bfa01896d9c)), closes [#1026](https://github.com/cacack/gedcom-go/issues/1026)
* **validator:** skip extension tags declared in a 7.0 HEAD.SCHMA ([d504406](https://github.com/cacack/gedcom-go/commit/d504406ed165949b60d25127468987ab16dff956)), closes [#1078](https://github.com/cacack/gedcom-go/issues/1078)
* **validator:** skip the null pointer in the media note partition check ([9096d02](https://github.com/cacack/gedcom-go/commit/9096d02df34db45a15ddc4c04c72374cec6f706e)), closes [#1067](https://github.com/cacack/gedcom-go/issues/1067)
* **validator:** stop reporting 5.x @#DROMAN@ and @#DUNKNOWN@ dates as invalid ([0e30a4b](https://github.com/cacack/gedcom-go/commit/0e30a4b6aec6836f39be8951f87d7924e5508c65)), closes [#1032](https://github.com/cacack/gedcom-go/issues/1032)
* **validator:** teach vendor registries the tags their exports carry ([1a2bec6](https://github.com/cacack/gedcom-go/commit/1a2bec66862135949042c611057c688d75bcf2ba)), closes [#1033](https://github.com/cacack/gedcom-go/issues/1033)

## [3.25.0](https://github.com/cacack/gedcom-go/compare/v3.24.0...v3.25.0) (2026-12-03)


### Features

* **encoder:** edit a field read under an alternate spelling in place in SyncTags ([4726bcc](https://github.com/cacack/gedcom-go/commit/4726bccdf5f3a3ecc3164b4d20033ce40d944881)), closes [#1016](https://github.com/cacack/gedcom-go/issues/1016)
* **encoder:** keep reordered structures' raw lines in SyncTags ([1304ded](https://github.com/cacack/gedcom-go/commit/1304dedc1f0e524830dad3434441a039e5fbea96)), closes [#1015](https://github.com/cacack/gedcom-go/issues/1015)
* re-export SyncTags and CheckEntityTags from the facade ([deaeea0](https://github.com/cacack/gedcom-go/commit/deaeea0d30a83abd1fa6ec7811835ce2f19d9112)), closes [#1017](https://github.com/cacack/gedcom-go/issues/1017)


### Bug Fixes

* **encoder:** move a FORM with its substructure when SyncTags relays out a media link ([ad7416a](https://github.com/cacack/gedcom-go/commit/ad7416ad00fe20f7f458e415153b361e466316f1)), closes [#1016](https://github.com/cacack/gedcom-go/issues/1016)
* **encoder:** place a structure added in a reordered group by its neighbors ([6a64709](https://github.com/cacack/gedcom-go/commit/6a6470990cdea8782239d1f785da0b928f61c798)), closes [#1015](https://github.com/cacack/gedcom-go/issues/1015)

## [3.24.0](https://github.com/cacack/gedcom-go/compare/v3.23.0...v3.24.0) (2026-12-02)


### Features

* **decoder:** leave SexDetail nil when SEX has only extension children ([54fc8d7](https://github.com/cacack/gedcom-go/commit/54fc8d7e80915c85222c479c5e266e9499707382)), closes [#1008](https://github.com/cacack/gedcom-go/issues/1008)
* **encoder:** reject Schema mappings that do not read back as written ([a05f0c9](https://github.com/cacack/gedcom-go/commit/a05f0c9674ee11f7274846eb9d7e30f0dbbbce8f)), closes [#1010](https://github.com/cacack/gedcom-go/issues/1010)
* **encoder:** write Document.Schema as HEAD.SCHMA on the hand-built header path ([afaa44f](https://github.com/cacack/gedcom-go/commit/afaa44f8c02894486301e11f756e35ef613d3b3e)), closes [#1010](https://github.com/cacack/gedcom-go/issues/1010)
* **gedcom:** drop extension blocks pointing outside a bounded subset ([bbdfd59](https://github.com/cacack/gedcom-go/commit/bbdfd595f8a61533686bb6cf8e72ecf9b2fdcbe6)), closes [#1009](https://github.com/cacack/gedcom-go/issues/1009)
* **gedcom:** keep extension subtags on events, attributes and child links ([fb8985b](https://github.com/cacack/gedcom-go/commit/fb8985b6cbcaa7896cb748611be8301406e57de6)), closes [#1009](https://github.com/cacack/gedcom-go/issues/1009)
* **gedcom:** require GEDCOM 7.0 for substructures under an LDS ordinance PLAC ([c247c61](https://github.com/cacack/gedcom-go/commit/c247c61f984a83b2246b27baedbb58faed802050)), closes [#1007](https://github.com/cacack/gedcom-go/issues/1007)
* **gedcom:** type the source citations and notes under an individual's SEX ([d92811b](https://github.com/cacack/gedcom-go/commit/d92811b94cb7dd06e925a1dced30a40f9d1d2307)), closes [#1008](https://github.com/cacack/gedcom-go/issues/1008)
* **gedcom:** type the substructures of an LDS ordinance PLAC ([d21c4ba](https://github.com/cacack/gedcom-go/commit/d21c4bafb91c8cf7a5a935f6c8598fd1632944f5)), closes [#1007](https://github.com/cacack/gedcom-go/issues/1007)
* **merge:** fold a once-only line keep holds with more lines beneath it ([b52c484](https://github.com/cacack/gedcom-go/commit/b52c4840ccd3788976e1700b1e6434011fd88cf6)), closes [#1011](https://github.com/cacack/gedcom-go/issues/1011)

## [3.23.0](https://github.com/cacack/gedcom-go/compare/v3.22.0...v3.23.0) (2026-11-30)


### Features

* **gedcom:** move a structure to a different parent ([f82ba80](https://github.com/cacack/gedcom-go/commit/f82ba800b64f7e816ecf6e23cff76c5fe490e8d6))

## [3.22.0](https://github.com/cacack/gedcom-go/compare/v3.21.0...v3.22.0) (2026-11-30)


### Features

* **gedcom:** add BirthDescendantsWithGenerations for birth-line walks ([87dd2cd](https://github.com/cacack/gedcom-go/commit/87dd2cdf3e2f8d092d3678529f4c8991793fae51)), closes [#998](https://github.com/cacack/gedcom-go/issues/998)
* **merge:** name the link a link-level media conflict came from ([dc61585](https://github.com/cacack/gedcom-go/commit/dc61585bdd22a5abd431010df0bc565354bad845)), closes [#999](https://github.com/cacack/gedcom-go/issues/999)


### Bug Fixes

* **merge:** give each link-level conflict its own Link path ([4851313](https://github.com/cacack/gedcom-go/commit/48513133f5e66ce2454724e5574d06ccf2f48e3a)), closes [#999](https://github.com/cacack/gedcom-go/issues/999)

## [3.21.0](https://github.com/cacack/gedcom-go/compare/v3.20.0...v3.21.0) (2026-11-30)


### Features

* **gedcom:** add BirthAncestorsWithGenerations for birth-line walks ([212229d](https://github.com/cacack/gedcom-go/commit/212229d7e87b27d80c50005b4a20dca06d51689e)), closes [#992](https://github.com/cacack/gedcom-go/issues/992)
* **gedcom:** add IsBirthPedigree for telling birth links from others ([8b9f4a4](https://github.com/cacack/gedcom-go/commit/8b9f4a48200ff3d248a4fc9c904600de666cd19d))
* **gedcom:** add PresumedLivingDecision naming the deciding event ([d8080fd](https://github.com/cacack/gedcom-go/commit/d8080fd682cbf12fd1f3ee6e3d9a79240eb689d4)), closes [#991](https://github.com/cacack/gedcom-go/issues/991)
* **gedcom:** add shared Parent and Pedigree to Sibling ([82e9c39](https://github.com/cacack/gedcom-go/commit/82e9c39b99ce2ab8bb07558289242a57d694cb38)), closes [#993](https://github.com/cacack/gedcom-go/issues/993)
* **merge:** merge two media records into one ([96e8c89](https://github.com/cacack/gedcom-go/commit/96e8c895e8c94c4ea73bb29bd130f8b67b0ad308)), closes [#990](https://github.com/cacack/gedcom-go/issues/990)


### Bug Fixes

* **gedcom:** prefer a birth link for a full sibling's Pedigree ([4c830c6](https://github.com/cacack/gedcom-go/commit/4c830c6af1be9be23650199ebe85d0779f3ae024)), closes [#993](https://github.com/cacack/gedcom-go/issues/993)
* **merge:** keep once-only lines of a folded media link from repeating ([f3df33f](https://github.com/cacack/gedcom-go/commit/f3df33f4d288699447544276c3d664a0e6d8c711)), closes [#990](https://github.com/cacack/gedcom-go/issues/990)
* **validator:** keep a child with any birth FAMC in the parent-age check ([ab79ed5](https://github.com/cacack/gedcom-go/commit/ab79ed5ef0121cc911f5afaeb57f5787c9b230d4)), closes [#994](https://github.com/cacack/gedcom-go/issues/994)
* **validator:** skip non-birth children in UNREASONABLE_PARENT_AGE ([d91f5b5](https://github.com/cacack/gedcom-go/commit/d91f5b529921e16f623c83aed15a7c8a67cef073)), closes [#994](https://github.com/cacack/gedcom-go/issues/994)

## [3.20.0](https://github.com/cacack/gedcom-go/compare/v3.19.0...v3.20.0) (2026-11-30)


### Features

* **converter:** write DATE values in their 7.0 written form ([a3c8d27](https://github.com/cacack/gedcom-go/commit/a3c8d27b38b4759c89f0c3ca495b8562c86f74a8)), closes [#987](https://github.com/cacack/gedcom-go/issues/987)
* **gedcom:** add Date.WrittenForm to spell a DATE value as a version writes it ([f7bab72](https://github.com/cacack/gedcom-go/commit/f7bab72c04c3f421536153b4d359d5913feba596)), closes [#983](https://github.com/cacack/gedcom-go/issues/983)
* **gedcom:** add Document.Citations to list a source's citations ([4a029cf](https://github.com/cacack/gedcom-go/commit/4a029cf3b6466e71b11474a0eda494edee782f63)), closes [#984](https://github.com/cacack/gedcom-go/issues/984)
* **validator:** report 5.5-only date forms in a 7.0 document ([f967ce5](https://github.com/cacack/gedcom-go/commit/f967ce559eb34af0cb9c17849ef5b83aad11a8f7)), closes [#986](https://github.com/cacack/gedcom-go/issues/986)
* **validator:** report 7.0 dates not in their written form ([b5aaf20](https://github.com/cacack/gedcom-go/commit/b5aaf201dc485d433a47b78940b41df25fc414d3)), closes [#983](https://github.com/cacack/gedcom-go/issues/983)


### Bug Fixes

* **converter:** write typed CHAN and CREA dates in their 7.0 written form ([7148940](https://github.com/cacack/gedcom-go/commit/7148940de9c64a4c312fe8f474c859ba89652e93)), closes [#987](https://github.com/cacack/gedcom-go/issues/987)
* **validator:** give DATE_V5_FORM a 7.0 form 7.0 accepts ([1dc9910](https://github.com/cacack/gedcom-go/commit/1dc991082a0a79b6fe11470fd0e550a9a5065341)), closes [#986](https://github.com/cacack/gedcom-go/issues/986)

## [3.19.0](https://github.com/cacack/gedcom-go/compare/v3.18.0...v3.19.0) (2026-11-29)


### Features

* **merge:** fold a once-only line such as SEX into keep's when the values match ([7ddc430](https://github.com/cacack/gedcom-go/commit/7ddc4304f90afe98457c0022de008cd3b125e174)), closes [#980](https://github.com/cacack/gedcom-go/issues/980)
* **validator:** exempt regnal Roman numerals from NAME_ALL_CAPS ([4e76219](https://github.com/cacack/gedcom-go/commit/4e76219de7eb7d77b116feb59a683f6926385afe)), closes [#977](https://github.com/cacack/gedcom-go/issues/977)
* **validator:** run the name style checks on typed PersonalName values ([ce51dc4](https://github.com/cacack/gedcom-go/commit/ce51dc42cddda22a22544b05a3cc04c3e4396121)), closes [#978](https://github.com/cacack/gedcom-go/issues/978)


### Bug Fixes

* **parser:** recover an XRef holding a tab like a spaced one ([4b405d4](https://github.com/cacack/gedcom-go/commit/4b405d4b803f09e2d4f368b63e19579126b9bcc3)), closes [#979](https://github.com/cacack/gedcom-go/issues/979)

## [3.18.0](https://github.com/cacack/gedcom-go/compare/v3.17.0...v3.18.0) (2026-11-28)


### Features

* **decoder:** keep extension subtags under a citation's DATA ([ca63aa7](https://github.com/cacack/gedcom-go/commit/ca63aa77b57781a2f5064e6cd64c53f8e2cf39dc)), closes [#974](https://github.com/cacack/gedcom-go/issues/974)
* **merge:** fold one named event into another, reporting conflicts ([62b5d0e](https://github.com/cacack/gedcom-go/commit/62b5d0ea38ba2241c951097cce705b6f60ed5844)), closes [#973](https://github.com/cacack/gedcom-go/issues/973)

## [3.17.0](https://github.com/cacack/gedcom-go/compare/v3.16.0...v3.17.0) (2026-11-26)


### Features

* **converter:** keep the epoch of an extension-calendar date as written ([c096ab8](https://github.com/cacack/gedcom-go/commit/c096ab87e5682db852c5450993ce3f2ddab94fc8)), closes [#969](https://github.com/cacack/gedcom-go/issues/969)
* **encoder:** cut a 5.x value so its whole line fits 255 bytes ([b114902](https://github.com/cacack/gedcom-go/commit/b11490271b753e6e499864b857c96702cd53ce3c)), closes [#967](https://github.com/cacack/gedcom-go/issues/967)
* **encoder:** cut a source's TITL, AUTH and PUBL and a citation's PAGE with CONC ([5e3b9a6](https://github.com/cacack/gedcom-go/commit/5e3b9a6dcaf4b1dcccbdcd48b112b02c7358e598)), closes [#967](https://github.com/cacack/gedcom-go/issues/967)
* **gedcom:** add SamePersonalName, one rule for when two NAME values match ([21ddcfb](https://github.com/cacack/gedcom-go/commit/21ddcfbe5f787b338b18d6583643ebe5ceef737c)), closes [#962](https://github.com/cacack/gedcom-go/issues/962)
* **gedcom:** cut a SetFullValue split so the whole line fits 255 bytes ([707b513](https://github.com/cacack/gedcom-go/commit/707b5137485466cf1800ef4dfa7b5d72c2b06b1b)), closes [#967](https://github.com/cacack/gedcom-go/issues/967)
* **gedcom:** order extension dates with no Original by their fields ([12df6d3](https://github.com/cacack/gedcom-go/commit/12df6d3aa3c5ab6ccc1a5f4998730a9b38309634)), closes [#969](https://github.com/cacack/gedcom-go/issues/969)
* **gedcom:** parent a level-jumped tag the same way in every reader ([7ebb1df](https://github.com/cacack/gedcom-go/commit/7ebb1dfdd750c3584db6aa62cff86789a5f11526)), closes [#968](https://github.com/cacack/gedcom-go/issues/968)
* **gedcom:** read a range or period end date with no calendar as Gregorian ([2ec2a37](https://github.com/cacack/gedcom-go/commit/2ec2a375a81e36c157c4962122de3e1ee624c872)), closes [#965](https://github.com/cacack/gedcom-go/issues/965)
* **gedcom:** read GEDCOM 7.0 extension calendars, months and epochs ([dbce52b](https://github.com/cacack/gedcom-go/commit/dbce52be156ceeaa01d17d82991106671717202f)), closes [#969](https://github.com/cacack/gedcom-go/issues/969)
* **gedcom:** record the source line of each event and attribute ([7ba7e15](https://github.com/cacack/gedcom-go/commit/7ba7e1537577de94b4cc56f478e43580cd8d941d)), closes [#964](https://github.com/cacack/gedcom-go/issues/964)
* **gedcom:** reject a B.C. epoch on a Hebrew or French Republican date ([6bebd9d](https://github.com/cacack/gedcom-go/commit/6bebd9dd92dd5f6a837b399d77cd3f7e975f4d07)), closes [#957](https://github.com/cacack/gedcom-go/issues/957)
* **merge:** add RepeatedNames and FoldRepeatedNames ([78498bc](https://github.com/cacack/gedcom-go/commit/78498bcf13b063a12b40b46ff29b681735ce7c1d)), closes [#962](https://github.com/cacack/gedcom-go/issues/962)
* **validator:** add a style check for a GIVN or SURN that disagrees with its NAME ([c5aa93e](https://github.com/cacack/gedcom-go/commit/c5aa93e5070be47e9334e6db36c06a3e245e2c14))
* **validator:** give no year credit to a date with an extension calendar ([5aba210](https://github.com/cacack/gedcom-go/commit/5aba210fab0d32614f593f91ab50b6728a06cf4c)), closes [#969](https://github.com/cacack/gedcom-go/issues/969)
* **validator:** hold an exact date's day to its month in the grammar check ([c5bd580](https://github.com/cacack/gedcom-go/commit/c5bd5800fc33687ef90cf139d9dfc6d981aadee6)), closes [#957](https://github.com/cacack/gedcom-go/issues/957)
* **validator:** read NAME surnames in duplicate detection as SplitPersonalName does ([86aa188](https://github.com/cacack/gedcom-go/commit/86aa188653f4f5cd491ba3f045ffe2d200e23873))
* **validator:** report a DATE that ParseDate cannot read, in every validator ([823aa8d](https://github.com/cacack/gedcom-go/commit/823aa8dbfd54d772feb35e2779fbcd797d631783)), closes [#966](https://github.com/cacack/gedcom-go/issues/966)

## [3.16.0](https://github.com/cacack/gedcom-go/compare/v3.15.0...v3.16.0) (2026-11-25)


### Features

* **decoder:** decode a header-only fragment with DecodeHeader ([57f7817](https://github.com/cacack/gedcom-go/commit/57f78175ad46375ac32ff109638231f9667cb208)), closes [#955](https://github.com/cacack/gedcom-go/issues/955)
* **gedcom:** export SplitPersonalName for the NAME value split ([026dad0](https://github.com/cacack/gedcom-go/commit/026dad0cc854af8b9a3c443fddeaaaf7ecf5f6da)), closes [#953](https://github.com/cacack/gedcom-go/issues/953)
* **gedcom:** move, set and remove lines within a record's Tags ([1d946c5](https://github.com/cacack/gedcom-go/commit/1d946c5afca91eebea641450398b6d0afd70ad6f)), closes [#954](https://github.com/cacack/gedcom-go/issues/954)
* **gedcom:** read and set a raw tag's value with its CONC/CONT lines ([3184078](https://github.com/cacack/gedcom-go/commit/3184078e2c4d9ce5a30afdb9756cd9b58cc6e192)), closes [#956](https://github.com/cacack/gedcom-go/issues/956)
* **gedcom:** replace a document's header with Document.ReplaceHeader ([724b482](https://github.com/cacack/gedcom-go/commit/724b482260f05339cf5a4202ce605a35ce03fbaa)), closes [#955](https://github.com/cacack/gedcom-go/issues/955)
* **merge:** find and fold repeated events within one record ([32d2692](https://github.com/cacack/gedcom-go/commit/32d2692b9eb237885f03b233c047f1811f17e155)), closes [#951](https://github.com/cacack/gedcom-go/issues/951)
* **merge:** fold a substructure into a sibling within one record ([ae8bce2](https://github.com/cacack/gedcom-go/commit/ae8bce2b85511f1613bc1bcd221b4f902ca006a7)), closes [#954](https://github.com/cacack/gedcom-go/issues/954)
* **validator:** add opt-in style checks for personal names ([4ba0ae3](https://github.com/cacack/gedcom-go/commit/4ba0ae37052ebdb0fc332511ab849cf1bbd16d5e)), closes [#952](https://github.com/cacack/gedcom-go/issues/952)


### Bug Fixes

* **decoder:** report a rejected line's ParseError from DecodeHeader ([ec4f1b1](https://github.com/cacack/gedcom-go/commit/ec4f1b1653d6bad48e56a4cebdceeb343a798910))
* **gedcom:** refuse continuation lines in RemoveChildren and MoveSubstructure ([3b11a42](https://github.com/cacack/gedcom-go/commit/3b11a42af5f92d905e9f43d1e60480ab0eefb07a))
* **merge:** compare continued values when folding repeated events ([d8b1ba2](https://github.com/cacack/gedcom-go/commit/d8b1ba2176cb0cc8f741aad4c21c5d584e55f282))
* **merge:** drop a folded substructure's CONT/CONC with its value ([fd4ed56](https://github.com/cacack/gedcom-go/commit/fd4ed56525f3822e34f5ef8e07d621d90d3d5a38))
* **merge:** treat only level+1 CONT/CONC as a value's continuation ([90c6613](https://github.com/cacack/gedcom-go/commit/90c6613875b569fdc30f3b5810b6c85951aac254))
* **validator:** report every name style check as a Warning ([6748b95](https://github.com/cacack/gedcom-go/commit/6748b95a057919403079baee0acd86d405640067))


### Performance Improvements

* **merge:** look fold targets up in a set built once from xrefs ([87cf129](https://github.com/cacack/gedcom-go/commit/87cf129571a24d67b1a37c75b5b082a9f2f9bcac))
* **merge:** read an event value without building a throwaway record ([e1c588b](https://github.com/cacack/gedcom-go/commit/e1c588b22e34d199aabeaac61f4eb42b9849a27d))
* **validator:** stop allocating per compared pair in duplicate detection ([91c9dd3](https://github.com/cacack/gedcom-go/commit/91c9dd31166eea0775dbf5be0a687f541d639b02)), closes [#949](https://github.com/cacack/gedcom-go/issues/949)

## [3.15.0](https://github.com/cacack/gedcom-go/compare/v3.14.0...v3.15.0) (2026-11-24)


### Features

* **gedcom:** find or create the OBJE record for a file and link it ([70c24db](https://github.com/cacack/gedcom-go/commit/70c24db73f270a3360e97c1c1202dd557ed74247)), closes [#926](https://github.com/cacack/gedcom-go/issues/926)
* **gedcom:** follow a family link only when both sides record it ([bc223e4](https://github.com/cacack/gedcom-go/commit/bc223e414519fe20a2424b9324af5122593262d9)), closes [#930](https://github.com/cacack/gedcom-go/issues/930)
* **merge:** add RemapXRefsContext to cancel an XRef remap ([2a0d3c8](https://github.com/cacack/gedcom-go/commit/2a0d3c8722d6fd37a048aa8bbe2afb333974b0d3)), closes [#944](https://github.com/cacack/gedcom-go/issues/944)
* **merge:** fold an event with value Y into one with an empty value ([7a01efe](https://github.com/cacack/gedcom-go/commit/7a01efe54e4940b6ac70fb3cd2ae3e9cf37ba5e8)), closes [#941](https://github.com/cacack/gedcom-go/issues/941)
* **merge:** merge two source or two repository records ([9e0771c](https://github.com/cacack/gedcom-go/commit/9e0771cbfac3328ca75d9f9b91571b01e4b748eb)), closes [#946](https://github.com/cacack/gedcom-go/issues/946)
* **validator:** add opt-in relatives signal to duplicate detection ([65804e3](https://github.com/cacack/gedcom-go/commit/65804e3c03a8a2d478a1f946fd660f09e6da6ac1)), closes [#932](https://github.com/cacack/gedcom-go/issues/932)
* **validator:** report family links the other record does not reciprocate ([60b1542](https://github.com/cacack/gedcom-go/commit/60b1542bc3ed2928bfaa60638ff4f0b2adc44854)), closes [#929](https://github.com/cacack/gedcom-go/issues/929)


### Bug Fixes

* **gedcom:** refuse a 5.x OBJE record for a path with no extension ([4352874](https://github.com/cacack/gedcom-go/commit/4352874bc9cfd2d3fd45dceefc275f052be6806a)), closes [#942](https://github.com/cacack/gedcom-go/issues/942)
* **merge:** fold only events and attributes under FoldEvents ([70558a1](https://github.com/cacack/gedcom-go/commit/70558a18d2700bd930f788b43b8ed3653dfa46b1)), closes [#940](https://github.com/cacack/gedcom-go/issues/940)
* **merge:** honor context cancellation in the dangling-pointer pass ([ceb0221](https://github.com/cacack/gedcom-go/commit/ceb0221f1a83be203233024ded158d897f4f828d)), closes [#944](https://github.com/cacack/gedcom-go/issues/944)
* **merge:** let an AncestryTreeID conflict stand for the dropped SOUR ([d1a0365](https://github.com/cacack/gedcom-go/commit/d1a03659650c1736ceb1516c1a3becbcc4340da8)), closes [#943](https://github.com/cacack/gedcom-go/issues/943)
* **merge:** list each dropped doc2 header structure once in HeaderConflicts ([ace976d](https://github.com/cacack/gedcom-go/commit/ace976debf431e1e8ddd5638d3da0befe92d3e73)), closes [#943](https://github.com/cacack/gedcom-go/issues/943)
* **validator:** stop an unrecorded sex costing a duplicate pair its weight ([fc51178](https://github.com/cacack/gedcom-go/commit/fc5117878a312a6d6e0668052b59687056727ae7)), closes [#932](https://github.com/cacack/gedcom-go/issues/932)

## [3.14.0](https://github.com/cacack/gedcom-go/compare/v3.13.0...v3.14.0) (2026-11-24)


### Features

* **gedcom:** allocate a free xref for a new record ([c13af8f](https://github.com/cacack/gedcom-go/commit/c13af8f29d4c2e085c861eacea68f342c4cf0151)), closes [#920](https://github.com/cacack/gedcom-go/issues/920)
* **gedcom:** read and append a record's media links ([e5291f2](https://github.com/cacack/gedcom-go/commit/e5291f2c3836a9775db84f97ae201962bef30ab2)), closes [#921](https://github.com/cacack/gedcom-go/issues/921)
* **merge:** add CombineOptions.KeepFirstHeader to keep doc1's header alone ([2f99384](https://github.com/cacack/gedcom-go/commit/2f99384389b8c6428b4f1f8ab9a5e85afd93dad7)), closes [#931](https://github.com/cacack/gedcom-go/issues/931)
* **merge:** add PrefixAllDoc2 to prefix every doc2 xref ([a27d356](https://github.com/cacack/gedcom-go/commit/a27d3565958eee5d2f5da25880cc8676f3713af3)), closes [#924](https://github.com/cacack/gedcom-go/issues/924)
* **merge:** fold an event of drop into keep's event of the same date ([cc52c62](https://github.com/cacack/gedcom-go/commit/cc52c623b520644693e1218d76965874429c64ac))


### Bug Fixes

* **merge:** document the RemapError a taken prefixed name gives under PrefixDoc2 ([05e1939](https://github.com/cacack/gedcom-go/commit/05e193905a0f7cd9f1efb77cd30a8513b33ed2d2)), closes [#925](https://github.com/cacack/gedcom-go/issues/925)
* **merge:** drop Layout from a zipped Combine result ([a4f8c18](https://github.com/cacack/gedcom-go/commit/a4f8c18cb08e84d44c01be17e93559e5e93ef566)), closes [#922](https://github.com/cacack/gedcom-go/issues/922)
* **merge:** keep a dangling doc2 pointer dangling under Combine ([15f1170](https://github.com/cacack/gedcom-go/commit/15f1170de6248b36a2852e57c47b3da7940ca299)), closes [#925](https://github.com/cacack/gedcom-go/issues/925)
* **merge:** report a hand-built doc2 header's dropped views under KeepFirstHeader ([159d443](https://github.com/cacack/gedcom-go/commit/159d44356d84a833bebce4ddd26a155c4ce96879)), closes [#931](https://github.com/cacack/gedcom-go/issues/931)
* **merge:** tell events apart by TYPE, TIME and PHRASE when folding ([e70ecfa](https://github.com/cacack/gedcom-go/commit/e70ecfa118b9dd1d0a47657ad45b396270652394))

## [3.13.0](https://github.com/cacack/gedcom-go/compare/v3.12.0...v3.13.0) (2026-11-24)


### Features

* add WithoutDiagnosed to drop issues the decoder already reported ([1db3198](https://github.com/cacack/gedcom-go/commit/1db3198f5b2573ddeca85d671df0c81e87cc8995)), closes [#880](https://github.com/cacack/gedcom-go/issues/880)
* **decoder:** name the record and tag path a diagnostic is in ([772ee55](https://github.com/cacack/gedcom-go/commit/772ee556c11f321c59c410155fab1dce1ff515d6)), closes [#909](https://github.com/cacack/gedcom-go/issues/909)
* **gedcom:** type an OBJE record's level-1 title and format ([2f33a32](https://github.com/cacack/gedcom-go/commit/2f33a32d5e7552f19c310b133aee0065c05cefd0)), closes [#879](https://github.com/cacack/gedcom-go/issues/879)
* **merge:** restore a split family's child order when zipping ([2a34106](https://github.com/cacack/gedcom-go/commit/2a341065474e466f733218cd434a9cef9ac16b60)), closes [#910](https://github.com/cacack/gedcom-go/issues/910)


### Bug Fixes

* **converter:** drop an OBJE record's level-1 title and format on a 5.5 -&gt; 7.0 upgrade ([d31c839](https://github.com/cacack/gedcom-go/commit/d31c839851d22d3e3f27c9372ae09f908655bcff)), closes [#879](https://github.com/cacack/gedcom-go/issues/879)

## [3.12.0](https://github.com/cacack/gedcom-go/compare/v3.11.0...v3.12.0) (2026-11-24)


### Features

* **gedcom:** read dates spelled out in English ([768a5d3](https://github.com/cacack/gedcom-go/commit/768a5d30cce6aa8268d3c7d77813a71ad1c519f4)), closes [#907](https://github.com/cacack/gedcom-go/issues/907)
* **validator:** score full dates and places in duplicate detection ([4630ffa](https://github.com/cacack/gedcom-go/commit/4630ffa7f41bfb68b99cf90dea14f68741b4a72b)), closes [#906](https://github.com/cacack/gedcom-go/issues/906)

## [3.11.0](https://github.com/cacack/gedcom-go/compare/v3.10.0...v3.11.0) (2026-11-24)


### Features

* **decoder:** decode a records-only fragment into an existing document ([d57dba6](https://github.com/cacack/gedcom-go/commit/d57dba6b0a3699b8740583b6e89d6de34d67f166))
* **decoder:** report blank lines as warnings and summarize repeats ([3bc8736](https://github.com/cacack/gedcom-go/commit/3bc8736656295ffd1818e65c3628a5838af94f77))
* **decoder:** report standard tags in the wrong place as MISPLACED_TAG ([40b7b7b](https://github.com/cacack/gedcom-go/commit/40b7b7b6457d58a30d0b40b91dd382e6cd66ba57))
* **encoder:** add EncodeRecord to write one record without a header ([5561256](https://github.com/cacack/gedcom-go/commit/5561256dc200810c0c364f6774071c072ca72c85))
* **encoder:** add opt-in layout-preserving encode ([fbdba57](https://github.com/cacack/gedcom-go/commit/fbdba578dc3e295440d4cfdca2a4e0411216d1d3))
* **encoder:** write HEAD.PLAC.FORM for a hand-built header ([f151a1c](https://github.com/cacack/gedcom-go/commit/f151a1ca8bb7211b9a86945dec25aae8f143e252)), closes [#875](https://github.com/cacack/gedcom-go/issues/875)
* **gedcom:** add generation-aware Ancestors and Descendants walks ([e3f3357](https://github.com/cacack/gedcom-go/commit/e3f3357748eea8c03e32df557f7204e64d00e557))
* **gedcom:** add record-level Diff of two documents ([9000cf7](https://github.com/cacack/gedcom-go/commit/9000cf70c10686a773d70ccac3b88c913d8dd5c1))
* **gedcom:** pair place-name parts with their FORM labels ([070906b](https://github.com/cacack/gedcom-go/commit/070906be2a2b6d2ef4a193f6ad077f36aaa28f05)), closes [#874](https://github.com/cacack/gedcom-go/issues/874)
* **gedcom:** presume whether an individual is living ([f9cba53](https://github.com/cacack/gedcom-go/commit/f9cba53eef991804dfff75b9d084f5849d6b56f1))
* **gedcom:** replace and remove records with the index kept in step ([f566de7](https://github.com/cacack/gedcom-go/commit/f566de7339b3bdc86cdee2a9f1a6bf24dd25f67c))
* **merge:** cut bounded subsets and zip them back together ([2bb5271](https://github.com/cacack/gedcom-go/commit/2bb5271688ae567e76cdbcb3610cfd7cc467eaa9))
* **merge:** merge two individuals or families into one ([10d33ad](https://github.com/cacack/gedcom-go/commit/10d33ad2d649513d1e6ee0015589ac598e66e25f))
* **validator:** find duplicate candidates between two documents ([c91aad3](https://github.com/cacack/gedcom-go/commit/c91aad3d0e0bd5e466464d91086a3c00fb78de31))


### Bug Fixes

* **decoder:** check a fragment is records only after dropping rejected records ([6b2b1cf](https://github.com/cacack/gedcom-go/commit/6b2b1cfc7769ae550ea27a4e037c4e168497e470))
* **decoder:** match blank-line parse errors on the whole message ([5abed70](https://github.com/cacack/gedcom-go/commit/5abed70f94c24b429c5ec95184e2f5ebc3dc3067))
* **decoder:** never report GEDCOM 7.0 CONT as misplaced ([e8b40d5](https://github.com/cacack/gedcom-go/commit/e8b40d595fade2470bc907710c0c9aecca29eb0b))
* **encoder:** write each source line at most once and drop layout on combine ([5a10eb6](https://github.com/cacack/gedcom-go/commit/5a10eb645378593ed6391d2fd15c091e8dee20aa))
* **gedcom:** drop a removed header line's sub-lines in subsets ([db2e193](https://github.com/cacack/gedcom-go/commit/db2e19399796c534fd99ec6ef68dc0a53bf1e4d4))
* **gedcom:** give each diff hunk its own Path and document nil-Tags records ([911d87d](https://github.com/cacack/gedcom-go/commit/911d87d58417f783479ef779ca94e60e237ed6f3))
* **merge:** carry a hand-built header's PlaceForm through Combine ([3fe8620](https://github.com/cacack/gedcom-go/commit/3fe8620035a5c18d65d577ccfb5eee52de89dd16)), closes [#875](https://github.com/cacack/gedcom-go/issues/875)
* **merge:** collapse a repeated pointer whatever its line order ([eb2afd2](https://github.com/cacack/gedcom-go/commit/eb2afd2c02e15039798c58c3165696f9db251399))
* **merge:** zip bounded-subset headers and type conflict reasons ([6aa4794](https://github.com/cacack/gedcom-go/commit/6aa4794ca1ae0eba9417c4d92421146a4543628b))
* **validator:** never pair an individual with itself across documents ([5eaeb35](https://github.com/cacack/gedcom-go/commit/5eaeb3514e70f2c9d14fc07f35f9382727bc4295))
* **validator:** return no pairs when both documents are the same ([d4ec6e2](https://github.com/cacack/gedcom-go/commit/d4ec6e2e24735e10d3ac3e2ecbb33014f967f4cb))

## [3.10.0](https://github.com/cacack/gedcom-go/compare/v3.9.0...v3.10.0) (2026-11-22)


### Features

* **gedcom:** keep extension subtags on SourceCitation ([71d79f0](https://github.com/cacack/gedcom-go/commit/71d79f0abb8e8b9f37fb66a40e580a3b526688fd)), closes [#864](https://github.com/cacack/gedcom-go/issues/864)
* **gedcom:** type the Y occurrence flag on named events ([1284f01](https://github.com/cacack/gedcom-go/commit/1284f010cebef31079396e580d9a5d518b3b3f12)), closes [#865](https://github.com/cacack/gedcom-go/issues/865)


### Bug Fixes

* **encoder:** write a lone @ identifier below level 0 ([2e29aea](https://github.com/cacack/gedcom-go/commit/2e29aeaf8651b333be33927a5c4d73a3369a1c02)), closes [#851](https://github.com/cacack/gedcom-go/issues/851)
* **parser:** find an all-digit tag after the level field ([6487ab1](https://github.com/cacack/gedcom-go/commit/6487ab1607d99970ecc37d5c8a22c61728dd3ca8)), closes [#851](https://github.com/cacack/gedcom-go/issues/851)


### Performance Improvements

* **validator:** skip Unicode transform for ASCII names ([6137011](https://github.com/cacack/gedcom-go/commit/61370111c9fbfe2c6a6dc6640343de2d4eb191c9)), closes [#871](https://github.com/cacack/gedcom-go/issues/871)

## [3.9.0](https://github.com/cacack/gedcom-go/compare/v3.8.0...v3.9.0) (2026-11-14)


### Features

* **gedcom:** add EventGeneric constant for the generic EVEN tag ([#775](https://github.com/cacack/gedcom-go/issues/775)) ([b8e56b1](https://github.com/cacack/gedcom-go/commit/b8e56b1d61ff76a2b69071a558af6c59d521dc53))
* **gedcom:** add json struct tags to the document model ([#754](https://github.com/cacack/gedcom-go/issues/754)) ([bc1118c](https://github.com/cacack/gedcom-go/commit/bc1118cb73a534de8b698a565bb075f70f0658f3)), closes [#37](https://github.com/cacack/gedcom-go/issues/37)


### Performance Improvements

* **validator:** skip types that cannot hold a nil element ([#846](https://github.com/cacack/gedcom-go/issues/846)) ([c412c1e](https://github.com/cacack/gedcom-go/commit/c412c1e99a284a5a5be9badd4064bf43c2631c8a))
* **validator:** stop the nil-element walk allocating per value ([#846](https://github.com/cacack/gedcom-go/issues/846)) ([6ad34f5](https://github.com/cacack/gedcom-go/commit/6ad34f58140925f1c617da31b0d557d2cbfe9d0d))

## [3.8.0](https://github.com/cacack/gedcom-go/compare/v3.7.0...v3.8.0) (2026-11-14)


### Features

* **gedzip:** classify GEDCOM 7 file paths for GEDZip ([#127](https://github.com/cacack/gedcom-go/issues/127)) ([c94516e](https://github.com/cacack/gedcom-go/commit/c94516e9844523b0a66f4326a679a9e3a42639cd))
* **gedzip:** cover inline media and check the written version ([#127](https://github.com/cacack/gedcom-go/issues/127)) ([48b3d06](https://github.com/cacack/gedcom-go/commit/48b3d0635b1b5f7caa6bf4bbf387b80fd456ee84))
* **gedzip:** read GEDZip archives with bounded, lazy media access ([#127](https://github.com/cacack/gedcom-go/issues/127)) ([1eee19b](https://github.com/cacack/gedcom-go/commit/1eee19b1dc88d2c80db94b9a8b62f4e4c106592b))
* **gedzip:** write GEDZip archives from a document and a media fs.FS ([#127](https://github.com/cacack/gedcom-go/issues/127)) ([5129a27](https://github.com/cacack/gedcom-go/commit/5129a27a7087b00c6b0537582ee120be3889f3cf))

## [3.7.0](https://github.com/cacack/gedcom-go/compare/v3.6.0...v3.7.0) (2026-11-13)


### Features

* accept a context in validator, converter, encoder, merge and LazyParser ([6edee8a](https://github.com/cacack/gedcom-go/commit/6edee8a664b981016014d19f9ecdb51868e155d8)), closes [#743](https://github.com/cacack/gedcom-go/issues/743)
* **charset:** add NewReaderWithOptions to replace invalid UTF-8 ([53733b0](https://github.com/cacack/gedcom-go/commit/53733b0b62e9c1a996eeacbd8cf68b2f2e350c0d)), closes [#710](https://github.com/cacack/gedcom-go/issues/710)
* **charset:** recognise CP437, CP850, MacRoman and Windows-1252 CHAR values ([768e915](https://github.com/cacack/gedcom-go/commit/768e9158ae3d0db88e52cf175b4def62e4bae09d)), closes [#735](https://github.com/cacack/gedcom-go/issues/735)
* **charset:** rename invalid-byte error types and add matchable sentinels ([1412818](https://github.com/cacack/gedcom-go/commit/1412818162bddfda426d640d53ca958d8204237b)), closes [#747](https://github.com/cacack/gedcom-go/issues/747)
* **converter:** add matchable error sentinels to Convert ([2646b4d](https://github.com/cacack/gedcom-go/commit/2646b4d68ad3a9c2f83b9746dcf7c17b5dde8421)), closes [#747](https://github.com/cacack/gedcom-go/issues/747)
* **converter:** map _FREL/_MREL to FAMC.PEDI and _MARNM to TYPE MARRIED names ([7c5538b](https://github.com/cacack/gedcom-go/commit/7c5538bf995cdfa8e72332270831e5537d147781)), closes [#732](https://github.com/cacack/gedcom-go/issues/732)
* **decoder,encoder:** keep inline OBJE link files in MediaLink.Files ([7e66dd3](https://github.com/cacack/gedcom-go/commit/7e66dd367cbac0bc79bf57b88eb66cc431a19041)), closes [#733](https://github.com/cacack/gedcom-go/issues/733)
* **decoder:** add DecodeRecord for typed streaming access ([9506f10](https://github.com/cacack/gedcom-go/commit/9506f10bf5fd055629e11cc7223f0eb70e29b5da)), closes [#712](https://github.com/cacack/gedcom-go/issues/712)
* **decoder:** bound lenient diagnostics and clip the input errors echo ([d20a30d](https://github.com/cacack/gedcom-go/commit/d20a30d175a94da1ba35e009696722f49cd72bb2)), closes [#744](https://github.com/cacack/gedcom-go/issues/744)
* **decoder:** honour DecodeOptions.Context during parsing and entity building ([99476f9](https://github.com/cacack/gedcom-go/commit/99476f94e4a011f317f6c5bca2d2b49b65168a5f)), closes [#743](https://github.com/cacack/gedcom-go/issues/743)
* **decoder:** let callers name the code page of CHAR ANSI ([bdf9295](https://github.com/cacack/gedcom-go/commit/bdf92950cfc503eaee0194e481859c6e3f39a515)), closes [#759](https://github.com/cacack/gedcom-go/issues/759)
* **decoder:** type citation DATE TIME/PHRASE, PLAC EXID, inline NOTE TRAN and repeated name pieces ([9e96e7f](https://github.com/cacack/gedcom-go/commit/9e96e7ff31d46879c3f94725c489505c1cb32fda)), closes [#787](https://github.com/cacack/gedcom-go/issues/787)
* **gedcom:** add Address.Text for the address text in either form ([fddae61](https://github.com/cacack/gedcom-go/commit/fddae614303fe4127d21fdf0866a6725df200eba)), closes [#774](https://github.com/cacack/gedcom-go/issues/774)
* **gedcom:** add ErrEmptyDate/ErrInvalidDate and coordinate error sentinels ([6a20aec](https://github.com/cacack/gedcom-go/commit/6a20aec997b800bfcfd4ed442971fe8cf44c5f77)), closes [#747](https://github.com/cacack/gedcom-go/issues/747)
* **gedcom:** add Find, FindAll and Subtree path helpers on Record and Header ([2344e91](https://github.com/cacack/gedcom-go/commit/2344e91bd1040c46c7bcb3e8b30cc576de41ad08)), closes [#749](https://github.com/cacack/gedcom-go/issues/749)
* **gedcom:** add NewDocument, AddRecord and ReindexXRefs ([222a2ba](https://github.com/cacack/gedcom-go/commit/222a2ba3bbc1c38dbd07b0cd9b69cde062d210bb)), closes [#748](https://github.com/cacack/gedcom-go/issues/748)
* **gedcom:** add Siblings, ParentLinks and AgeAt ([6d3b9a3](https://github.com/cacack/gedcom-go/commit/6d3b9a32f1700263b89025ef47808dc66b3418e2))
* **gedcom:** detect vendor from SOUR.NAME and SOUR.CORP, add 15 vendors ([31f6ec0](https://github.com/cacack/gedcom-go/commit/31f6ec079352121113ea41fefa02b2982b39262b)), closes [#731](https://github.com/cacack/gedcom-go/issues/731)
* **gedcom:** export ErrBelowMinimumAge and ErrEventBeforeBirth sentinels ([fcf5d83](https://github.com/cacack/gedcom-go/commit/fcf5d830f555437796db85b9dbe2a7ac4937f689)), closes [#817](https://github.com/cacack/gedcom-go/issues/817)
* **gedcom:** type _FREL/_MREL child relationships and _MARNM married names ([0ff575c](https://github.com/cacack/gedcom-go/commit/0ff575cac65ebaf3a89ea6828e437d0ced0e1a12)), closes [#732](https://github.com/cacack/gedcom-go/issues/732)
* **gedcom:** type CHAN, CREA, REFN, UID and citations on SUBM, REPO, NOTE and SNOTE ([094c9f9](https://github.com/cacack/gedcom-go/commit/094c9f9c4ed508dee9857277576ef5c4897f0bef)), closes [#786](https://github.com/cacack/gedcom-go/issues/786)
* **gedcom:** type HUSB/WIFE AGE on family events and AGE on attributes ([c3c94ad](https://github.com/cacack/gedcom-go/commit/c3c94addf09951224402b6b5be07564a97bda8d8)), closes [#736](https://github.com/cacack/gedcom-go/issues/736)
* **gedcom:** type record-level RESN on individuals and families ([75ac119](https://github.com/cacack/gedcom-go/commit/75ac1192baaf4eaa70e94eaeb550c17cfc8e1801)), closes [#739](https://github.com/cacack/gedcom-go/issues/739)
* **gedcom:** type source ABBR, DATA and citation EVEN/ROLE and OBJE ([e474e8b](https://github.com/cacack/gedcom-go/commit/e474e8b794af3c9627d1fe6901bd1c4e24d40e19)), closes [#737](https://github.com/cacack/gedcom-go/issues/737)
* **merge:** add ErrNilDocument and ErrInvalidOptions sentinels ([1c901c4](https://github.com/cacack/gedcom-go/commit/1c901c45a7581ae411a9d3ef25a595044a380a2d)), closes [#747](https://github.com/cacack/gedcom-go/issues/747)
* **validator:** add opt-in grammar conformance check generated from spec tables ([a624f6c](https://github.com/cacack/gedcom-go/commit/a624f6c16e9715b70ab54de7150b94c8aa820ff9)), closes [#742](https://github.com/cacack/gedcom-go/issues/742)
* **validator:** compute age findings with gedcom.AgeAt ([587ab30](https://github.com/cacack/gedcom-go/commit/587ab30cc0cda12dc1f5f33f0d170c34466948f8))
* **validator:** report DUPLICATE_XREF for records sharing an XRef ([5297903](https://github.com/cacack/gedcom-go/commit/52979037d87b68356f3f35321db61573df7ad48b)), closes [#724](https://github.com/cacack/gedcom-go/issues/724)


### Bug Fixes

* **charset:** decode UTF-8 bytes under a legacy CHAR declaration as UTF-8 ([ea4f196](https://github.com/cacack/gedcom-go/commit/ea4f19623dfc1c354cdc8d28cf3e5997ac5d9c08)), closes [#709](https://github.com/cacack/gedcom-go/issues/709) [#425](https://github.com/cacack/gedcom-go/issues/425)
* **charset:** honour ReaderOptions.ANSI only for single-byte code pages ([69b57cb](https://github.com/cacack/gedcom-go/commit/69b57cb63e0b145284230f4175a6c3b031be6625)), closes [#759](https://github.com/cacack/gedcom-go/issues/759)
* **converter:** check the context while copying on the same-version 7.0 path ([2400f43](https://github.com/cacack/gedcom-go/commit/2400f43a5e134b62d8359d8066e253e3e3668f62))
* **converter:** drop version-foreign structures and complete the 5.x header ([90ad446](https://github.com/cacack/gedcom-go/commit/90ad446c7d403a666bbd96d78ec24eb387f10e40)), closes [#705](https://github.com/cacack/gedcom-go/issues/705)
* **converter:** drop version-foreign structures between 7.0 and 5.5 ([f8786b3](https://github.com/cacack/gedcom-go/commit/f8786b397db6e5b4559d2e601946a151f08687a4)), closes [#794](https://github.com/cacack/gedcom-go/issues/794)
* **converter:** keep SNOTE UIDs and drop SUBM REFN on entity-only downgrade ([9d07644](https://github.com/cacack/gedcom-go/commit/9d076448da94ac7739469736c2bf4b230383b41c)), closes [#786](https://github.com/cacack/gedcom-go/issues/786)
* **converter:** keep typed media type and source-invalid values on enum conversion ([3a0dec3](https://github.com/cacack/gedcom-go/commit/3a0dec3f8cd72c8c93198241bbb7b062b5a0a967)), closes [#704](https://github.com/cacack/gedcom-go/issues/704)
* **converter:** leave inline OBJE and SOUR inside extensions unpromoted ([c9d0c23](https://github.com/cacack/gedcom-go/commit/c9d0c231dfb4a8add5e6182f95bd3422288338f4)), closes [#840](https://github.com/cacack/gedcom-go/issues/840)
* **converter:** map FORM media types in Record.Tags ([2bb0b48](https://github.com/cacack/gedcom-go/commit/2bb0b485018a284e7ba5f491de3de4ceda6a0070)), closes [#777](https://github.com/cacack/gedcom-go/issues/777)
* **converter:** map media types after OBJE record demotion to 5.5 ([633423a](https://github.com/cacack/gedcom-go/commit/633423ae26a55666684a43d1f6b1e32da9a25f2f)), closes [#777](https://github.com/cacack/gedcom-go/issues/777)
* **converter:** move SDATE phrases in the entity as in record tags ([86aa29f](https://github.com/cacack/gedcom-go/commit/86aa29f0191abcd39347aadb4bdf36ff94d88d67))
* **converter:** promote inline source citations to SOUR records on 7.0 upgrade ([eeba8ca](https://github.com/cacack/gedcom-go/commit/eeba8ca004e6b08aced8438cb812677789002a4b)), closes [#738](https://github.com/cacack/gedcom-go/issues/738) [#793](https://github.com/cacack/gedcom-go/issues/793)
* **converter:** re-escape @ after splicing passes on upgrade to 7.0 ([eeacb13](https://github.com/cacack/gedcom-go/commit/eeacb13db90c583dbf7f3ed34473b7d3327e415e)), closes [#773](https://github.com/cacack/gedcom-go/issues/773)
* **converter:** re-escape @ in raw text values between 5.x and 7.0 ([e5774d9](https://github.com/cacack/gedcom-go/commit/e5774d9decda90a4b2f539eb30cc01aa45d22f25)), closes [#773](https://github.com/cacack/gedcom-go/issues/773)
* **converter:** replace the last slash pair in the _MARNM married name ([862b09f](https://github.com/cacack/gedcom-go/commit/862b09fa061efa0b89f0520e38a81bc4246542ae)), closes [#756](https://github.com/cacack/gedcom-go/issues/756)
* **converter:** report and bound 7.0 OBJE record demotion to 5.5 ([7787a4c](https://github.com/cacack/gedcom-go/commit/7787a4c9d4b481c07c9f6493b49ce8a0869598f9)), closes [#794](https://github.com/cacack/gedcom-go/issues/794)
* **converter:** rewrite a vendor VERS spelling on same-version conversion ([b7d34e6](https://github.com/cacack/gedcom-go/commit/b7d34e67c351dbe8dff36d9260c4eae3edef105f)), closes [#741](https://github.com/cacack/gedcom-go/issues/741)
* **converter:** rewrite typed RESN on records with no Tags ([208e27b](https://github.com/cacack/gedcom-go/commit/208e27bbf8768b61f6fd988068554fa99b845b2b))
* **converter:** skip XRefs dangling pointers name when adding records ([968674e](https://github.com/cacack/gedcom-go/commit/968674eca800f81478a9794aa2c7fef7df44d7d9)), closes [#738](https://github.com/cacack/gedcom-go/issues/738)
* **converter:** translate B.C. epochs and date phrases between 5.x and 7.0 ([9268974](https://github.com/cacack/gedcom-go/commit/926897417565116e173559fe3d51f7ed156bfc24)), closes [#722](https://github.com/cacack/gedcom-go/issues/722)
* **converter:** translate enumeration vocabularies between 5.x and 7.0 ([24f1ddb](https://github.com/cacack/gedcom-go/commit/24f1ddbcc18a24351b23c825d1fb7811be5bd52c)), closes [#704](https://github.com/cacack/gedcom-go/issues/704)
* **converter:** walk downgraded shared notes for foreign structures ([4676b6d](https://github.com/cacack/gedcom-go/commit/4676b6d18bbe7d499f7905d39b7e98dacd27791f))
* **decoder:** bound INVALID_ENCODING diagnostics and skip them in Decode ([d972aa3](https://github.com/cacack/gedcom-go/commit/d972aa3fd5887915f1e6e6b48654dc3c06917edb)), closes [#710](https://github.com/cacack/gedcom-go/issues/710)
* **decoder:** clarify DecodeRecord strict mode and report the line of a bad first line ([2f7d46e](https://github.com/cacack/gedcom-go/commit/2f7d46eef560fa77571e6d6f3d7cbe859395e907)), closes [#712](https://github.com/cacack/gedcom-go/issues/712)
* **decoder:** classify dropped level-0 lines from their full text ([c86c5f4](https://github.com/cacack/gedcom-go/commit/c86c5f4ce1dbe326b509453517da7ef65beb426a)), closes [#744](https://github.com/cacack/gedcom-go/issues/744)
* **decoder:** fold CONT/CONC into Header.SourceData.Copyright ([7f63799](https://github.com/cacack/gedcom-go/commit/7f63799ced20315164b627aa6571662d3eba6e38)), closes [#785](https://github.com/cacack/gedcom-go/issues/785)
* **decoder:** only treat record-shaped dropped lines as level-0 boundaries ([8765790](https://github.com/cacack/gedcom-go/commit/87657908ba1d910be4687b6f0994063418048732)), closes [#723](https://github.com/cacack/gedcom-go/issues/723)
* **decoder:** read Header.Language and Copyright at level 1 and type HEAD.SOUR.DATA ([cda08f3](https://github.com/cacack/gedcom-go/commit/cda08f3cc4dabf38c7862ffa95c53c62a3dffac7)), closes [#785](https://github.com/cacack/gedcom-go/issues/785)
* **decoder:** read the name suffix after the surname slashes ([a2c667f](https://github.com/cacack/gedcom-go/commit/a2c667f2bf585fe478ce50e42f25ce1173059157)), closes [#756](https://github.com/cacack/gedcom-go/issues/756)
* **decoder:** recover from invalid UTF-8 bytes in lenient mode ([57b6451](https://github.com/cacack/gedcom-go/commit/57b6451ee0f594c640df1ffe539fd1f9dfd3a030)), closes [#710](https://github.com/cacack/gedcom-go/issues/710)
* **decoder:** report duplicate XRefs and unknown level-0 record types ([e35436d](https://github.com/cacack/gedcom-go/commit/e35436de0626c5b9d0ef206d2b63f4bb877c06bd)), closes [#724](https://github.com/cacack/gedcom-go/issues/724)
* **decoder:** skip a record whose level-0 line is dropped ([296bc71](https://github.com/cacack/gedcom-go/commit/296bc7160c8dd933ce56be10a58db9930e7b2062)), closes [#723](https://github.com/cacack/gedcom-go/issues/723)
* **decoder:** stop reporting standard record structures as UNKNOWN_TAG ([bb54ff8](https://github.com/cacack/gedcom-go/commit/bb54ff86771c309a5767b6e55d6bd13e6b46720b)), closes [#730](https://github.com/cacack/gedcom-go/issues/730)
* **decoder:** type every event payload and fold event/attribute continuations ([762ea2a](https://github.com/cacack/gedcom-go/commit/762ea2a35c58a1a75d8d95f088b426a60d3d7c28)), closes [#734](https://github.com/cacack/gedcom-go/issues/734)
* **decoder:** type inline-text source citations in InlineText ([c999e20](https://github.com/cacack/gedcom-go/commit/c999e20c2b36fb144dd1bd02844dc22c59c7978d)), closes [#738](https://github.com/cacack/gedcom-go/issues/738)
* **encoder:** match ChildLinks to CHIL lines in linear time ([cfeaca6](https://github.com/cacack/gedcom-go/commit/cfeaca63ecf7d2db9380290965dfd77256bf3b72))
* **encoder:** write 5.5.1 OBJE record media type as TYPE ([0ede45e](https://github.com/cacack/gedcom-go/commit/0ede45e5cfe65bda65dd498d40b7f5db98d5fd0a))
* **encoder:** write a GEDCOM 7.0 phrase-only AGE from the entity ([49a8896](https://github.com/cacack/gedcom-go/commit/49a8896d9483be7cf058dee7f9531c1ac984e19c)), closes [#795](https://github.com/cacack/gedcom-go/issues/795)
* **encoder:** write an empty first name piece when repeats follow ([a43cd78](https://github.com/cacack/gedcom-go/commit/a43cd78d646731647627a6c98255a1b6b2349f05)), closes [#787](https://github.com/cacack/gedcom-go/issues/787)
* **encoder:** write phrase-only HUSB/WIFE AGE for 7.0 output ([2090b74](https://github.com/cacack/gedcom-go/commit/2090b745fc87f2b722b8886c8e7310c98de78d39))
* **gedcom:** accept French sextile leap days and refuse month-only rollover ([fe4ab3b](https://github.com/cacack/gedcom-go/commit/fe4ab3bfbfc93708c0250e8420dcc4d2badd3bcb)), closes [#727](https://github.com/cacack/gedcom-go/issues/727)
* **gedcom:** check Julian, Hebrew and French Republican days in Validate and ToGregorian ([777f5f3](https://github.com/cacack/gedcom-go/commit/777f5f36545eb2ef42ca919fdde12ffd4565a34c)), closes [#727](https://github.com/cacack/gedcom-go/issues/727)
* **gedcom:** compute ValidateParentChildDates and ValidateMarriageDates ages with AgeAt ([e360a83](https://github.com/cacack/gedcom-go/commit/e360a83cb1e25b05e33e4fe819f642c44d850ebc)), closes [#817](https://github.com/cacack/gedcom-go/issues/817)
* **gedcom:** count spouse-age phrases toward 7.0 on family events only ([9f26554](https://github.com/cacack/gedcom-go/commit/9f2655441e8ba266b3a81b5e7538fc058e5cd34f)), closes [#736](https://github.com/cacack/gedcom-go/issues/736)
* **gedcom:** inspect source citations in RequiresGEDCOM7 ([780cfd8](https://github.com/cacack/gedcom-go/commit/780cfd8537c1d45630666ebaa6ea68b3ec57dc2a)), closes [#811](https://github.com/cacack/gedcom-go/issues/811)
* **gedcom:** name every DetectedEncoding value and clarify its contract ([09a33c4](https://github.com/cacack/gedcom-go/commit/09a33c4fad099654f2d196be8d7ab480c417a5a8))
* **gedcom:** reject a whole dual year of 0 and align range-order messages ([92e7577](https://github.com/cacack/gedcom-go/commit/92e7577f6fcbaf5b70bf13de1c71360e8cfd705b)), closes [#701](https://github.com/cacack/gedcom-go/issues/701)
* **gedcom:** reject day 0, year 0, signed numbers and reversed ranges ([94d2478](https://github.com/cacack/gedcom-go/commit/94d24783b5112f48576297be9023b2d723aabb58)), closes [#701](https://github.com/cacack/gedcom-go/issues/701)
* **gedcom:** report 7.0 for source TEXT MIME/LANG and DATA.EVEN.DATE PHRASE ([667418a](https://github.com/cacack/gedcom-go/commit/667418a1b55aea53d9f7037c247924b1730361b6)), closes [#737](https://github.com/cacack/gedcom-go/issues/737)
* **gedcom:** report the [#787](https://github.com/cacack/gedcom-go/issues/787) typed 7.0-only fields in RequiresGEDCOM7 ([0f75eec](https://github.com/cacack/gedcom-go/commit/0f75eec0413cb017674052236c122b81c42e0e37))
* **gedcom:** use the historical French Republican sextile years ([eac0133](https://github.com/cacack/gedcom-go/commit/eac0133b6ce2b67555926bb490a3f21b6c42921e)), closes [#720](https://github.com/cacack/gedcom-go/issues/720)
* **merge:** keep the first definition of a shared XRef in Combine ([b0cb969](https://github.com/cacack/gedcom-go/commit/b0cb969a95e1233c58780e61c2fb6bb8646c40e3)), closes [#724](https://github.com/cacack/gedcom-go/issues/724)
* **parser:** keep a one-shot read error met while peeking for a BOM ([2454172](https://github.com/cacack/gedcom-go/commit/2454172efb0e790cbfcd3ef22bd5d83891f35663))
* **parser:** skip a leading UTF-8 BOM in record iterators and LazyParser ([575ba9f](https://github.com/cacack/gedcom-go/commit/575ba9f524fdae9a8fa9cd2ffe82e70e866990f1)), closes [#792](https://github.com/cacack/gedcom-go/issues/792)
* **parser:** treat a nil context as never cancelled in BuildIndexContext ([28cca10](https://github.com/cacack/gedcom-go/commit/28cca10dcde59e7f1b22b8e3f4a11e94650be24b))
* **validator:** do not hold a VERS-less header to the guessed grammar ([0dc47ef](https://github.com/cacack/gedcom-go/commit/0dc47eff1edde168b651b5baa99ad93cb9dc2ebc)), closes [#742](https://github.com/cacack/gedcom-go/issues/742)
* **validator:** report nameless individuals as MISSING_NAME heuristic ([010d272](https://github.com/cacack/gedcom-go/commit/010d272170c8704200f45dc161855c726afce61b)), closes [#721](https://github.com/cacack/gedcom-go/issues/721)
* **validator:** veto duplicate pairs only on exact birth dates ([f2b0263](https://github.com/cacack/gedcom-go/commit/f2b026390366c0d897eb9874f4d364ad05b93ae0))
* **validator:** veto duplicate pairs with contradicting birth years or sexes ([6d76272](https://github.com/cacack/gedcom-go/commit/6d76272f68bf59d8615ee5a7d554a40c620c920a)), closes [#728](https://github.com/cacack/gedcom-go/issues/728)
* **version:** read VERS 7.1 as GEDCOM 7.0 and normalize vendor version spellings ([7738d2a](https://github.com/cacack/gedcom-go/commit/7738d2a3368918b029ed029298da78e93c7c2c76)), closes [#741](https://github.com/cacack/gedcom-go/issues/741)


### Performance Improvements

* **validator:** bound StreamingValidator memory on multi-million-record files ([7d1ed7d](https://github.com/cacack/gedcom-go/commit/7d1ed7d579f5fce1b603c507ff2bfde0b9af7e81)), closes [#778](https://github.com/cacack/gedcom-go/issues/778)

## [3.6.0](https://github.com/cacack/gedcom-go/compare/v3.5.0...v3.6.0) (2026-11-11)


### Features

* **decoder:** add SyncEntities to rebuild typed entities from Tags ([eb04976](https://github.com/cacack/gedcom-go/commit/eb04976d64085130afc275839e30ebc89b8283d2)), closes [#772](https://github.com/cacack/gedcom-go/issues/772)
* **decoder:** type event FAMC, LDS STAT.DATE and 5.5 ASSO.TYPE ([9eb0001](https://github.com/cacack/gedcom-go/commit/9eb0001e7cf44f35104a7eebe457d5328b9a59fd)), closes [#740](https://github.com/cacack/gedcom-go/issues/740)
* **encoder:** add SyncTags to carry typed edits into raw tags ([8bb1d64](https://github.com/cacack/gedcom-go/commit/8bb1d643984645c6f871ef19e4af9872a028cc34)), closes [#725](https://github.com/cacack/gedcom-go/issues/725)
* **encoder:** reject input the decoder cannot read back ([5f99d02](https://github.com/cacack/gedcom-go/commit/5f99d029fe70d39ff122fb1e18a17313e8f860c0)), closes [#726](https://github.com/cacack/gedcom-go/issues/726)
* **gedcom:** add nil-safe name and first-event accessors ([535f476](https://github.com/cacack/gedcom-go/commit/535f476ec317e29d28c4a6a132ff92580a825733)), closes [#714](https://github.com/cacack/gedcom-go/issues/714)
* **validator:** make ENTITY_TAGS_DIVERGED opt-in via CheckEntityTags ([70b2269](https://github.com/cacack/gedcom-go/commit/70b22692ed66fa9f95fa207c067a810f31c8868c)), closes [#725](https://github.com/cacack/gedcom-go/issues/725)
* **validator:** report typed edits the encoder would not write ([d1efac7](https://github.com/cacack/gedcom-go/commit/d1efac74b9a6be0d20e0b93b65b023e30d53e9cd)), closes [#725](https://github.com/cacack/gedcom-go/issues/725)


### Bug Fixes

* **converter:** re-derive typed entities from the converted Tags ([827f3f4](https://github.com/cacack/gedcom-go/commit/827f3f4c614781e09a9fdfb43959166a349a4973)), closes [#772](https://github.com/cacack/gedcom-go/issues/772)
* **decoder:** unescape typed text by the version the document is read as ([97b57d2](https://github.com/cacack/gedcom-go/commit/97b57d2c7610dc559279b55538f5db389143b40a)), closes [#708](https://github.com/cacack/gedcom-go/issues/708)
* **encoder,decoder:** escape @ in typed text by the output version's rule ([3bdc802](https://github.com/cacack/gedcom-go/commit/3bdc802f76df0aa16eb3dbad2c6662f144a2bb0c)), closes [#708](https://github.com/cacack/gedcom-go/issues/708)
* **encoder:** bound the SyncTags alignment of a changed tag group ([943dbc7](https://github.com/cacack/gedcom-go/commit/943dbc7870c2d058445d28a91172e8958e89808a)), closes [#725](https://github.com/cacack/gedcom-go/issues/725)
* **encoder:** do not carry Header.Encoding into a 7.0 header in SyncTags ([a751d75](https://github.com/cacack/gedcom-go/commit/a751d75c99eda5aaa40e936be2ff996fc65b3a7f)), closes [#725](https://github.com/cacack/gedcom-go/issues/725)
* **encoder:** escape typed text before the CONC split ([1386a8b](https://github.com/cacack/gedcom-go/commit/1386a8b407df1d1cc126e714ebca93247d43d434)), closes [#708](https://github.com/cacack/gedcom-go/issues/708)
* **encoder:** keep spaced and subordinate identifiers readable on encode ([52bcb27](https://github.com/cacack/gedcom-go/commit/52bcb271280de159ec1e97e5909f628037d658d0)), closes [#726](https://github.com/cacack/gedcom-go/issues/726)
* **encoder:** keep undated LDS STAT and gate event FAMC by event type ([c386af4](https://github.com/cacack/gedcom-go/commit/c386af4f315747d343527e6848b3aebfb0e4a658)), closes [#740](https://github.com/cacack/gedcom-go/issues/740)
* **encoder:** report raw tags the encoder refuses as ErrSyncBaseline ([53dc404](https://github.com/cacack/gedcom-go/commit/53dc40450c8b993441c2395a11838c736092cffd)), closes [#725](https://github.com/cacack/gedcom-go/issues/725)
* **encoder:** write ASSO, LDS STAT and event FAMC valid for the output version ([9550bfc](https://github.com/cacack/gedcom-go/commit/9550bfceda73c388bd428db579d3bbb950fd0a68)), closes [#740](https://github.com/cacack/gedcom-go/issues/740)
* **gedcom:** keep the ADDR payload apart from ADR1 in Address ([27f8e1f](https://github.com/cacack/gedcom-go/commit/27f8e1f7c77ea2c711004b95950a040656506f69)), closes [#706](https://github.com/cacack/gedcom-go/issues/706)
* **validator:** report when ENTITY_TAGS_DIVERGED cannot be checked ([2bdaac4](https://github.com/cacack/gedcom-go/commit/2bdaac4385e593f5aadf4fb618ad2ec7f92cf5e8)), closes [#725](https://github.com/cacack/gedcom-go/issues/725)

## [3.5.0](https://github.com/cacack/gedcom-go/compare/v3.4.0...v3.5.0) (2026-11-09)


### Features

* **decoder:** read _UID into UIDs and keep it through encode and convert ([2c7ee79](https://github.com/cacack/gedcom-go/commit/2c7ee7924da507d3f7419a3afb0aade14e3838b9)), closes [#715](https://github.com/cacack/gedcom-go/issues/715)


### Bug Fixes

* **charset:** bound the ANSEL combining marks held before a base character ([37ba386](https://github.com/cacack/gedcom-go/commit/37ba386d556ae48cbe08865355e080769e8322db)), closes [#716](https://github.com/cacack/gedcom-go/issues/716) [#753](https://github.com/cacack/gedcom-go/issues/753)
* **encoder:** write entity-built records from their text and own tags ([7c18ba7](https://github.com/cacack/gedcom-go/commit/7c18ba7aedaf9e4fce897895a9b84747b58ad006)), closes [#707](https://github.com/cacack/gedcom-go/issues/707) [#711](https://github.com/cacack/gedcom-go/issues/711)
* **encoder:** write only extension tags from an entity's own Tags ([4f035cd](https://github.com/cacack/gedcom-go/commit/4f035cda1aa791c7b009325a34f7f5310c78ed76))
* **gedcom:** apply the Hebrew dehiyot to the weekdays they name ([f0dd870](https://github.com/cacack/gedcom-go/commit/f0dd870b142727705267a835fdd5584f518bb3e9)), closes [#702](https://github.com/cacack/gedcom-go/issues/702)
* **validator:** bound the given-name length duplicate detection compares ([55cfa6d](https://github.com/cacack/gedcom-go/commit/55cfa6d62cf27ddc76769a1a6819599769b0326a)), closes [#717](https://github.com/cacack/gedcom-go/issues/717)
* **validator:** skip the @VOID@ null pointer in orphaned-reference checks ([25ffe9a](https://github.com/cacack/gedcom-go/commit/25ffe9a0cd75823e58a3d82107bfdc99f9e4ec98)), closes [#703](https://github.com/cacack/gedcom-go/issues/703)

## [3.4.0](https://github.com/cacack/gedcom-go/compare/v3.3.0...v3.4.0) (2026-11-08)


### Features

* **decoder:** type GEDCOM 7.0 PHRASE beside the value it qualifies ([bf978ce](https://github.com/cacack/gedcom-go/commit/bf978ce7ea163f8ae0ce33a2575a4c9eb0b76ae5)), closes [#450](https://github.com/cacack/gedcom-go/issues/450)
* **decoder:** type submission records (SUBN) as gedcom.Submission ([8986578](https://github.com/cacack/gedcom-go/commit/898657881bd97435cc00abadef1bd61d3fc1d5e3)), closes [#452](https://github.com/cacack/gedcom-go/issues/452)
* **decoder:** type the standard header structures ([8f96f0e](https://github.com/cacack/gedcom-go/commit/8f96f0e301656e473c99f4562c0c4db0d28ed529)), closes [#676](https://github.com/cacack/gedcom-go/issues/676)
* **merge:** add CombineOptions.IgnoreEncodingMismatch ([b7074c7](https://github.com/cacack/gedcom-go/commit/b7074c7a209843cf9635b2960dbbb1a3354d253e)), closes [#568](https://github.com/cacack/gedcom-go/issues/568)
* **validator:** report nil elements in a hand-built document ([c12ffae](https://github.com/cacack/gedcom-go/commit/c12ffaea7b5d6e4f535f9e82a497f8cd2c108e5e)), closes [#457](https://github.com/cacack/gedcom-go/issues/457)


### Bug Fixes

* **converter:** add a missing GEDC.VERS on same-version conversion ([9737eba](https://github.com/cacack/gedcom-go/commit/9737ebaf903847b296abe180de1144de583c4537)), closes [#615](https://github.com/cacack/gedcom-go/issues/615)
* **converter:** clear family HUSB/WIFE PHRASE on a 7.0 downgrade ([5c715d8](https://github.com/cacack/gedcom-go/commit/5c715d8d1a1f715d37dfb4385bb0c1ab5f26ac27)), closes [#450](https://github.com/cacack/gedcom-go/issues/450)
* **converter:** clear the 7.0 DATE PHRASE from typed dates on a 7.0 downgrade ([90f76e7](https://github.com/cacack/gedcom-go/commit/90f76e72fc8fa82f55181e497f23c96c85e07ba1)), closes [#691](https://github.com/cacack/gedcom-go/issues/691)
* **converter:** drop 5.5.1 FONE/ROMN on conversion to 7.0 or 5.5 ([290f5b1](https://github.com/cacack/gedcom-go/commit/290f5b1b9cbe5ae955422da4ec537ffa76404082)), closes [#694](https://github.com/cacack/gedcom-go/issues/694)
* **converter:** drop FONE/ROMN before other 7.0 steps and on 7.0 to 5.5 ([b7a506f](https://github.com/cacack/gedcom-go/commit/b7a506f01ac9ce080576b55ffa726e19e3e4fe87)), closes [#694](https://github.com/cacack/gedcom-go/issues/694)
* **converter:** drop SUBN records and HEAD.SUBN on a 7.0 upgrade ([ad7e446](https://github.com/cacack/gedcom-go/commit/ad7e446d300c9873923a33a65227f1010ceb615a))
* **converter:** drop the 7.0-only tags a downgrade reports as lost ([592f10d](https://github.com/cacack/gedcom-go/commit/592f10d1515e56c8ac81375f3378e26608a246f1)), closes [#570](https://github.com/cacack/gedcom-go/issues/570)
* **converter:** flag non-Gregorian header dates converted to 7.0 ([2c34c94](https://github.com/cacack/gedcom-go/commit/2c34c94adf6ddde8fe44342545a39c9263aed873)), closes [#617](https://github.com/cacack/gedcom-go/issues/617)
* **converter:** keep dropped 7.0 tags out of entity-written records ([5fef54d](https://github.com/cacack/gedcom-go/commit/5fef54d6d39bdb0ed15f7abe3bb165b980410d25)), closes [#570](https://github.com/cacack/gedcom-go/issues/570)
* **converter:** order converted headers by target grammar and add GEDC.FORM ([53e0be3](https://github.com/cacack/gedcom-go/commit/53e0be31be4273b1f6c86d4e3503e33c6dfa19fa)), closes [#465](https://github.com/cacack/gedcom-go/issues/465)
* **converter:** prune @VOID@ from typed Submission on downgrade ([8a5c3e3](https://github.com/cacack/gedcom-go/commit/8a5c3e30c55561d362195b4581f3bd9815cf00c8)), closes [#452](https://github.com/cacack/gedcom-go/issues/452)
* **converter:** remove @VOID@ pointers on a 7.0 to 5.x downgrade ([87b61b6](https://github.com/cacack/gedcom-go/commit/87b61b6ede0e79e7faf10409501b8cd680345f83)), closes [#670](https://github.com/cacack/gedcom-go/issues/670)
* **converter:** report dual-year records by their 7.0 XRefs ([b6035a2](https://github.com/cacack/gedcom-go/commit/b6035a25015e908f12d128088978cd9d7c0084f0))
* **converter:** set DeclaredVersion when adding a missing GEDC.VERS ([165955e](https://github.com/cacack/gedcom-go/commit/165955e66b8a884266b031e1c07edad6adc0e799)), closes [#615](https://github.com/cacack/gedcom-go/issues/615)
* **converter:** split one-line shared notes and floor the CONC limit ([7bbf8f3](https://github.com/cacack/gedcom-go/commit/7bbf8f323cdb982547c58df56395b0bf77c996c9)), closes [#671](https://github.com/cacack/gedcom-go/issues/671)
* **converter:** split over-length values with CONC on a 7.0 to 5.x downgrade ([540bd5b](https://github.com/cacack/gedcom-go/commit/540bd5b6942605297275cc691051863e12fa2337)), closes [#671](https://github.com/cacack/gedcom-go/issues/671)
* **converter:** stop reporting CONT as converted on upgrade to 7.0 ([dbada2a](https://github.com/cacack/gedcom-go/commit/dbada2a4c65c265495321524a609ff58344ac771)), closes [#422](https://github.com/cacack/gedcom-go/issues/422)
* **converter:** upgrade NOTE records to SNOTE and report dual years for 7.0 ([6951c05](https://github.com/cacack/gedcom-go/commit/6951c05f3c52354dbe466fd10a0c0119120b235f)), closes [#567](https://github.com/cacack/gedcom-go/issues/567)
* **decoder:** keep a GEDCOM 7.0 DATE PHRASE when the DATE value does not parse ([5761676](https://github.com/cacack/gedcom-go/commit/5761676c6ee7225b7c984def2c1161ae7731c972)), closes [#695](https://github.com/cacack/gedcom-go/issues/695)
* **decoder:** read Header.Encoding from HEAD.CHAR at level 1 only ([3abcb47](https://github.com/cacack/gedcom-go/commit/3abcb47027c41d53fd2b3d9576416696d4784e59)), closes [#464](https://github.com/cacack/gedcom-go/issues/464)
* **decoder:** report HUSB/WIFE under individual events and attributes ([c1c8c53](https://github.com/cacack/gedcom-go/commit/c1c8c53457e97e816cf6dffb41c9e15d7ed7da7a)), closes [#475](https://github.com/cacack/gedcom-go/issues/475)
* **decoder:** report unknown header tags ([c013768](https://github.com/cacack/gedcom-go/commit/c0137688d62acca1307e3c3c3de420bec6da164f)), closes [#429](https://github.com/cacack/gedcom-go/issues/429) [#449](https://github.com/cacack/gedcom-go/issues/449)
* **decoder:** type 5.5.1 FONE and ROMN name variations ([38858fe](https://github.com/cacack/gedcom-go/commit/38858fef949aaaf8b354a0578757d69321848b73)), closes [#453](https://github.com/cacack/gedcom-go/issues/453)
* **encoder:** add GEDC.FORM when retargeting an existing GEDC to 5.x ([83e24f0](https://github.com/cacack/gedcom-go/commit/83e24f056d6cb35615eff163adb90640f3999da4)), closes [#674](https://github.com/cacack/gedcom-go/issues/674)
* **encoder:** copy a retagged SNOTE pointer instead of editing the caller's tag ([269e297](https://github.com/cacack/gedcom-go/commit/269e29712c35446bb73cb84a9cb90104397d8999))
* **encoder:** gate hand-built header order on the parsed version ([6ee1c63](https://github.com/cacack/gedcom-go/commit/6ee1c63f8b0839f3d9773b58b2a79b7f253ed285)), closes [#696](https://github.com/cacack/gedcom-go/issues/696)
* **encoder:** judge a DATE PHRASE by the written value and gate FONE/ROMN to 5.5.1 ([63fdb78](https://github.com/cacack/gedcom-go/commit/63fdb7856be654ef183081ad87f430d49283462f)), closes [#691](https://github.com/cacack/gedcom-go/issues/691) [#692](https://github.com/cacack/gedcom-go/issues/692)
* **encoder:** keep name variations when the output version is unknown ([69640e9](https://github.com/cacack/gedcom-go/commit/69640e9149ae019448fdd92122164226c2380a28)), closes [#692](https://github.com/cacack/gedcom-go/issues/692)
* **encoder:** read a GEDCOM 7 patch TargetVersion as 7.0 ([3b86f99](https://github.com/cacack/gedcom-go/commit/3b86f99b25ee36dc420299292d368e9e922af8b6)), closes [#696](https://github.com/cacack/gedcom-go/issues/696)
* **encoder:** write a 7.0 pointer to an SNOTE record as SNOTE ([5f641ab](https://github.com/cacack/gedcom-go/commit/5f641ab4f163c4c1102dbc9abfa374d754006d52)), closes [#471](https://github.com/cacack/gedcom-go/issues/471)
* **encoder:** write a GEDCOM 7.0 DATE PHRASE from ParsedDate.Phrase ([8a9a61a](https://github.com/cacack/gedcom-go/commit/8a9a61a11247e8e03b3e5480843d0fb2c1e4d46e)), closes [#691](https://github.com/cacack/gedcom-go/issues/691)
* **encoder:** write name variations only for the version that defines them ([27de5f2](https://github.com/cacack/gedcom-go/commit/27de5f2b36180006af432b9ed8c49efb3fa1659f)), closes [#692](https://github.com/cacack/gedcom-go/issues/692)
* **encoder:** write no CONC for 7.0 and split 5.x CONC between non-spaces ([b3b7869](https://github.com/cacack/gedcom-go/commit/b3b78699df7faa5a43adf8a6b7685055e73d281a)), closes [#565](https://github.com/cacack/gedcom-go/issues/565)
* **gedcom:** find a @VOID@ record in Records when XRefMap is nil ([7a3da2b](https://github.com/cacack/gedcom-go/commit/7a3da2b2d4b05d2493ab2621ee3c99aef39eaeb1)), closes [#672](https://github.com/cacack/gedcom-go/issues/672)
* **gedcom:** treat @VOID@ as an ordinary identifier outside GEDCOM 7.0 ([296ecd0](https://github.com/cacack/gedcom-go/commit/296ecd033765ef2cf4ee10ef0a1695ace305fe7a)), closes [#614](https://github.com/cacack/gedcom-go/issues/614)
* **gedcom:** treat @VOID@ as null when no version is declared ([b684fbe](https://github.com/cacack/gedcom-go/commit/b684fbedcec19b0671068dd575a6d41aca3240f0)), closes [#672](https://github.com/cacack/gedcom-go/issues/672)
* **merge:** accept an identity remap of a @VOID@ record ([a0b163e](https://github.com/cacack/gedcom-go/commit/a0b163ecd38e9048bd142cb8723861177a4b975f)), closes [#397](https://github.com/cacack/gedcom-go/issues/397)
* **merge:** point encoding refusal at IgnoreEncodingMismatch ([c966644](https://github.com/cacack/gedcom-go/commit/c9666447b3cfbbf48bd8156e9f05005a4d07f09d)), closes [#568](https://github.com/cacack/gedcom-go/issues/568)
* **merge:** skip records with non-pointer XRefs in RemapXRefs ([5c6e8d9](https://github.com/cacack/gedcom-go/commit/5c6e8d9730dcd98d4b0f9eeaf946e3020e842b8b)), closes [#397](https://github.com/cacack/gedcom-go/issues/397)
* **merge:** take doc2's header views whole when its structure is adopted ([6d04467](https://github.com/cacack/gedcom-go/commit/6d04467c41d32eb4e24e752f7481a759d9ddc3dc)), closes [#676](https://github.com/cacack/gedcom-go/issues/676)
* **parser:** keep a level-0 XRef line with no tag so it owns its subordinates ([91df553](https://github.com/cacack/gedcom-go/commit/91df5535701b98370f08d958f2dfb973a62c59e9)), closes [#398](https://github.com/cacack/gedcom-go/issues/398)
* **parser:** recover an unterminated XRef before HEAD or TRLR ([3409b32](https://github.com/cacack/gedcom-go/commit/3409b32975d71aed09a41b8d65607aec006d7e7a)), closes [#416](https://github.com/cacack/gedcom-go/issues/416)
* **validator:** divide name edit distance by rune length, not bytes ([1e5dc1f](https://github.com/cacack/gedcom-go/commit/1e5dc1ff6b3270fe04cc012c4ac05d04630094dd)), closes [#545](https://github.com/cacack/gedcom-go/issues/545)
* **validator:** locate nil elements in records sharing an XRef ([ca8a5e5](https://github.com/cacack/gedcom-go/commit/ca8a5e50cfa2581dd885eec6053b925e7e549aac)), closes [#457](https://github.com/cacack/gedcom-go/issues/457)
* **validator:** report dangling note pointers in substructures ([437e73f](https://github.com/cacack/gedcom-go/commit/437e73fbb74d3971174c7c458defabda250d4e97)), closes [#535](https://github.com/cacack/gedcom-go/issues/535)
* **validator:** report dangling note pointers owned by events, names and citations in streaming mode ([9a97808](https://github.com/cacack/gedcom-go/commit/9a978083bd560257e6c4080fb19fb59dffad939b)), closes [#673](https://github.com/cacack/gedcom-go/issues/673)
* **validator:** run every ValidateAll check in QualityReport ([2ecaa2c](https://github.com/cacack/gedcom-go/commit/2ecaa2c667b87354db980bb5f3b70c476241c228)), closes [#544](https://github.com/cacack/gedcom-go/issues/544)
* **version:** ignore an identifier-bearing HEAD in DetectVersion ([ca8614d](https://github.com/cacack/gedcom-go/commit/ca8614d50c271dbcb04ba91d502540f6686835d2)), closes [#415](https://github.com/cacack/gedcom-go/issues/415)

## [3.3.0](https://github.com/cacack/gedcom-go/compare/v3.2.0...v3.3.0) (2026-10-25)


### Features

* **charset:** decode CHAR ANSI, LATIN1 and ISO-8859-1 as Windows-1252 ([59262d1](https://github.com/cacack/gedcom-go/commit/59262d18f0235f2158bc7ca637bc7e1c6105fc2a)), closes [#564](https://github.com/cacack/gedcom-go/issues/564)
* **gedcom:** type source citations and notes on PersonalName ([763dedb](https://github.com/cacack/gedcom-go/commit/763dedb7174fec89bb970cf9d65888249c71a31a)), closes [#643](https://github.com/cacack/gedcom-go/issues/643)


### Bug Fixes

* **decoder:** fold CONT/CONC into Source fields and citation PAGE ([0b84f92](https://github.com/cacack/gedcom-go/commit/0b84f92b04f94c9439b6d3c3cbda8435f8065070)), closes [#442](https://github.com/cacack/gedcom-go/issues/442)

## [3.2.0](https://github.com/cacack/gedcom-go/compare/v3.1.0...v3.2.0) (2026-10-12)


### Bug Fixes

* **charset:** document ANSEL mark flush across CONC and dedupe emit loop ([cf21cb3](https://github.com/cacack/gedcom-go/commit/cf21cb3d46b8e1cffb3c896d6b4b7bb374ea242c)), closes [#431](https://github.com/cacack/gedcom-go/issues/431)
* **charset:** keep ANSEL combining mark before line terminator on its line ([573949c](https://github.com/cacack/gedcom-go/commit/573949c9f1c56bd6005a32296fe085dc7f9435b1)), closes [#431](https://github.com/cacack/gedcom-go/issues/431)
* **encoder:** guard hand-built header fields against line breaks ([c66814b](https://github.com/cacack/gedcom-go/commit/c66814bd638cbb5b6c5415da6508fe63c6c890e5)), closes [#466](https://github.com/cacack/gedcom-go/issues/466)
* **encoder:** reject a line break in a tag name or identifier ([59ed5ae](https://github.com/cacack/gedcom-go/commit/59ed5aea047af4ccfce70480588c16fbe1d7d2ae)), closes [#466](https://github.com/cacack/gedcom-go/issues/466)
* **gedcom:** bound Bounds to real days and make FrenchToJDN closed-form ([5e4225c](https://github.com/cacack/gedcom-go/commit/5e4225c680698ea280faf33427fb7100e6ccf43c)), closes [#566](https://github.com/cacack/gedcom-go/issues/566)
* **gedcom:** clear DualYear when ToGregorian converts a dual date ([9ed5142](https://github.com/cacack/gedcom-go/commit/9ed514249d7b5408b840cd51bdda7cd8f4cc7654)), closes [#631](https://github.com/cacack/gedcom-go/issues/631)
* **gedcom:** compare years across calendars via JDN ([df45b71](https://github.com/cacack/gedcom-go/commit/df45b714a00c8c5398d707aa323940d9b1bf6783)), closes [#618](https://github.com/cacack/gedcom-go/issues/618)
* **gedcom:** keep B.C. dual year off 0 and document dual-year contracts ([7550bc2](https://github.com/cacack/gedcom-go/commit/7550bc20bc04c6a7055c4e1ff5cf8a58336d3718)), closes [#621](https://github.com/cacack/gedcom-go/issues/621)
* **gedcom:** read dual dates in New Style in Compare and YearsBetween ([5572f6d](https://github.com/cacack/gedcom-go/commit/5572f6dcc3d33d1833c8d2816dbbd8e267715289)), closes [#563](https://github.com/cacack/gedcom-go/issues/563)
* **gedcom:** reject negative months in Bounds and make JDNToFrench closed-form ([2d60428](https://github.com/cacack/gedcom-go/commit/2d60428f819a856c5179f14f709a70e4bc1ec05e)), closes [#566](https://github.com/cacack/gedcom-go/issues/566)
* **gedcom:** resolve short dual-year suffixes to the following year ([7b41baf](https://github.com/cacack/gedcom-go/commit/7b41bafe5ca0136c532c0b2574b08a6289f48292)), closes [#621](https://github.com/cacack/gedcom-go/issues/621)
* **validator:** cap approximate-date ordering checks at WARNING ([5b750c8](https://github.com/cacack/gedcom-go/commit/5b750c867d7e7dd8e232140214ffb5d4ea0902ea)), closes [#632](https://github.com/cacack/gedcom-go/issues/632)
* **validator:** place cross-calendar birth dates with an invalid day on their month ([83ae670](https://github.com/cacack/gedcom-go/commit/83ae6700e7b27e2606c2351e619aa97a12bf907b)), closes [#618](https://github.com/cacack/gedcom-go/issues/618)
* **validator:** raise date-ordering ERRORs only when the dates prove them ([ee72e9a](https://github.com/cacack/gedcom-go/commit/ee72e9ab129cd772028778e91f0e580ec19d1100)), closes [#566](https://github.com/cacack/gedcom-go/issues/566)
* **validator:** read cross-calendar birth dates from their first day ([be5a921](https://github.com/cacack/gedcom-go/commit/be5a9212b83640b8788080c0c9665f1b39a7b563)), closes [#618](https://github.com/cacack/gedcom-go/issues/618)


### Documentation

* label v3.2.0 behaviour changes and release as 3.2.0 ([df7b351](https://github.com/cacack/gedcom-go/commit/df7b351aab65d02cd13cf77f6e452f0454b110b0))

## [3.1.0](https://github.com/cacack/gedcom-go/compare/v3.0.0...v3.1.0) (2026-10-11)


### Bug Fixes

* **charset:** document scanner step contract and test probe wiring ([413cafa](https://github.com/cacack/gedcom-go/commit/413cafa0b25a619ad8893171fb6cd60d504b1314)), closes [#592](https://github.com/cacack/gedcom-go/issues/592)
* **charset:** keep a read error that arrives with the 3rd BOM byte ([56c8096](https://github.com/cacack/gedcom-go/commit/56c8096bd76c44bd35518be54d5b8aa87fd5906a)), closes [#593](https://github.com/cacack/gedcom-go/issues/593)
* **charset:** keep bytes read before a BOM-detection read error ([52b6a85](https://github.com/cacack/gedcom-go/commit/52b6a853cbc5d47f58c1497d74d881b1834d0bf0)), closes [#593](https://github.com/cacack/gedcom-go/issues/593)
* **charset:** probe only the header when detecting encoding ([5c5e2c1](https://github.com/cacack/gedcom-go/commit/5c5e2c146ffdd123ba155e7c87c6fde87837c437)), closes [#577](https://github.com/cacack/gedcom-go/issues/577)
* **charset:** replay probed header bytes when the probe read fails ([40c62e5](https://github.com/cacack/gedcom-go/commit/40c62e5cbb989847bc20d2be084ef7bc71d2da74)), closes [#577](https://github.com/cacack/gedcom-go/issues/577)
* **charset:** scan the header probe incrementally ([d7a2cb8](https://github.com/cacack/gedcom-go/commit/d7a2cb810295b0709c98deb24d964b1a64e7d511)), closes [#592](https://github.com/cacack/gedcom-go/issues/592)
* **charset:** validate the bytes read while checking for a UTF-8 BOM ([5642df1](https://github.com/cacack/gedcom-go/commit/5642df1e72750ae24e6c565ff4c7629f7aefa9c5)), closes [#593](https://github.com/cacack/gedcom-go/issues/593)
* **converter:** add VERS under an existing GEDC instead of a second GEDC ([61b1a39](https://github.com/cacack/gedcom-go/commit/61b1a3980561882fe005b221149bd5b428808d0d)), closes [#602](https://github.com/cacack/gedcom-go/issues/602)
* **converter:** build the 7.0 -&gt; 7.0 XRef mapping once and pin its contract ([7a5c95a](https://github.com/cacack/gedcom-go/commit/7a5c95a02793f2de9b26c4db2ddab6947190a1a8)), closes [#604](https://github.com/cacack/gedcom-go/issues/604)
* **converter:** find spaced 5.5.1 pointers when rewriting XRefs for 7.0 ([ede7599](https://github.com/cacack/gedcom-go/commit/ede7599b2a47f5e9a2a51c178a6f86fd569b910f)), closes [#591](https://github.com/cacack/gedcom-go/issues/591)
* **converter:** keep @VOID@ as the null pointer in a 7.0 source ([04da14d](https://github.com/cacack/gedcom-go/commit/04da14ddb268e34d239ab1f6f8da6fe750476479)), closes [#603](https://github.com/cacack/gedcom-go/issues/603)
* **converter:** keep dangling XRef rewrites from joining unrelated records ([55557f6](https://github.com/cacack/gedcom-go/commit/55557f6707de54e2631dad45a8cff2b45f56dae9)), closes [#590](https://github.com/cacack/gedcom-go/issues/590)
* **converter:** normalize invalid xrefs when converting 7.0 to 7.0 ([eea52d9](https://github.com/cacack/gedcom-go/commit/eea52d9a90f51e9ee97829484fa6eb7379a7e47e)), closes [#604](https://github.com/cacack/gedcom-go/issues/604)
* **converter:** pin XRef rewriting alongside calendar translation ([f3df888](https://github.com/cacack/gedcom-go/commit/f3df88816bd319145463e19aab6f4fcc96392d36)), closes [#590](https://github.com/cacack/gedcom-go/issues/590)
* **converter:** rename a 5.5.1 record named @VOID@ when converting to 7.0 ([928f478](https://github.com/cacack/gedcom-go/commit/928f4783726f902cc3ec5f868a74fd408175ce0a)), closes [#603](https://github.com/cacack/gedcom-go/issues/603)
* **converter:** reserve valid dangling pointers when rewriting XRefs ([b74f7af](https://github.com/cacack/gedcom-go/commit/b74f7af39121c82c415ff56871f2de838eed814d)), closes [#590](https://github.com/cacack/gedcom-go/issues/590)
* **converter:** rewrite XRefs invalid in GEDCOM 7.0, not just uppercase them ([52ef167](https://github.com/cacack/gedcom-go/commit/52ef1675a486baeca0ea189f387ab94de451dd05)), closes [#590](https://github.com/cacack/gedcom-go/issues/590)
* **converter:** translate calendar syntax in header DATE values ([3d650bd](https://github.com/cacack/gedcom-go/commit/3d650bd3aa67067778f580834acf7f0071988292)), closes [#605](https://github.com/cacack/gedcom-go/issues/605)
* **converter:** translate citation dates and tighten calendar reporting ([ba1e9cd](https://github.com/cacack/gedcom-go/commit/ba1e9cd5e02b91da0f745535ea8a4885f3937243)), closes [#589](https://github.com/cacack/gedcom-go/issues/589)
* **converter:** translate DATE calendar syntax between 5.5.x and 7.0 ([5af1456](https://github.com/cacack/gedcom-go/commit/5af1456ad3ab7eb399a53299539170b7b1ea2627)), closes [#589](https://github.com/cacack/gedcom-go/issues/589)
* **decoder:** accept spaced identifiers in GEDCOM 5.5 and 5.5.1 ([66acea3](https://github.com/cacack/gedcom-go/commit/66acea3ef6eb80df71a9fda094aa638a00c1c8dd)), closes [#579](https://github.com/cacack/gedcom-go/issues/579)
* **decoder:** relax xref grammar only for a declared 5.5/5.5.1 header ([93b08a6](https://github.com/cacack/gedcom-go/commit/93b08a6424755e74172b6f96942b42ab97581eeb)), closes [#579](https://github.com/cacack/gedcom-go/issues/579)
* **gedcom:** accept GEDCOM 7 calendar keywords in ParseDate ([442a246](https://github.com/cacack/gedcom-go/commit/442a24651bba5a95ef97886cfe1ac3b74c974184)), closes [#581](https://github.com/cacack/gedcom-go/issues/581)
* **gedcom:** count BCE years astronomically in YearsBetween fallback ([09708f0](https://github.com/cacack/gedcom-go/commit/09708f0651ad708eafd8cbbc484e5a72cda518ec)), closes [#588](https://github.com/cacack/gedcom-go/issues/588)
* **gedcom:** document version-agnostic calendar parsing and pin keyword edge cases ([0190b19](https://github.com/cacack/gedcom-go/commit/0190b19cfdc754432fe1d43f0fa17f74c8dff932)), closes [#581](https://github.com/cacack/gedcom-go/issues/581)
* **gedcom:** honor a @VOID@ mapping key at pointer sites outside GEDCOM 7.0 ([2ba988e](https://github.com/cacack/gedcom-go/commit/2ba988e5935e5653b3fe911a6dddb7923f405285)), closes [#603](https://github.com/cacack/gedcom-go/issues/603)
* **gedcom:** recognize 5.5.1 spaced pointers in validator, merge and subset ([eaea05c](https://github.com/cacack/gedcom-go/commit/eaea05c5b2f5463a456184fb82ed838da13a2537)), closes [#591](https://github.com/cacack/gedcom-go/issues/591)
* **gedcom:** reject nonexistent days in Date.ToTime ([4ac3cd2](https://github.com/cacack/gedcom-go/commit/4ac3cd2b4315ec364dac6e023caae2ab62d183c6)), closes [#601](https://github.com/cacack/gedcom-go/issues/601)
* **gedcom:** rewrite spaced pointers in Apply and classify without allocating ([e334ecd](https://github.com/cacack/gedcom-go/commit/e334ecdc15b55a39c2c8c20877d4f24d121509c4)), closes [#579](https://github.com/cacack/gedcom-go/issues/579)
* **gedcom:** share the @VOID@ constant and document Apply's version gate ([86b17db](https://github.com/cacack/gedcom-go/commit/86b17db4c3e726738522182aeac9e6a22521ec1a)), closes [#603](https://github.com/cacack/gedcom-go/issues/603)
* **gedcom:** use astronomical years for BCE dates in Date.ToTime ([28f2af7](https://github.com/cacack/gedcom-go/commit/28f2af732cee192e8ec0c30f0dc3192a980c0d78)), closes [#588](https://github.com/cacack/gedcom-go/issues/588)
* **gedcom:** validate range end dates and BCE leap years in Date.Validate ([f946b08](https://github.com/cacack/gedcom-go/commit/f946b0877093273ed8edf0598617a50424b983fa)), closes [#580](https://github.com/cacack/gedcom-go/issues/580)
* **merge:** carry doc2's declared version into Combine when doc1 has none ([7fbeb87](https://github.com/cacack/gedcom-go/commit/7fbeb872d701b99f4b8b5b68fcccadf3448b52b7)), closes [#591](https://github.com/cacack/gedcom-go/issues/591)
* **merge:** keep DeclaredVersion in step with doc1's raw GEDC in Combine ([49f5aa7](https://github.com/cacack/gedcom-go/commit/49f5aa7c07c72ab340378d8272d9e63954ac8dfa)), closes [#591](https://github.com/cacack/gedcom-go/issues/591)
* **parser:** always record the error that stops TolerateOnly parsing ([ac585cd](https://github.com/cacack/gedcom-go/commit/ac585cd6ab9f2f5ead6980adb86db95c49268373)), closes [#579](https://github.com/cacack/gedcom-go/issues/579)
* **parser:** apply MaxLineBytes to every line scanner ([331f1b2](https://github.com/cacack/gedcom-go/commit/331f1b2a9d4a2cbbe77d175eec9b60c96378b03a)), closes [#578](https://github.com/cacack/gedcom-go/issues/578)
* **parser:** count MaxLineBytes as line content on every path ([86f5187](https://github.com/cacack/gedcom-go/commit/86f5187eb14e479e12bc28fe3d88f78cb2a7c963)), closes [#578](https://github.com/cacack/gedcom-go/issues/578)
* **parser:** report exact byte offsets from RecordIterator and LazyParser iterators ([2138fa1](https://github.com/cacack/gedcom-go/commit/2138fa1d50102e558cd1645ac10b972e133fed19)), closes [#502](https://github.com/cacack/gedcom-go/issues/502)
* **validator:** compare duplicate birth years astronomically ([33b066f](https://github.com/cacack/gedcom-go/commit/33b066f3200dedc76211530712649fd651016b48)), closes [#606](https://github.com/cacack/gedcom-go/issues/606)
* **validator:** give duplicate birth-year credit only to real years ([d2b8695](https://github.com/cacack/gedcom-go/commit/d2b8695de472cd6ca184f4a8301942b61696f152)), closes [#606](https://github.com/cacack/gedcom-go/issues/606)
* **validator:** give malformed "0 BC" birth years no year credit ([abed4c2](https://github.com/cacack/gedcom-go/commit/abed4c28edcd8c3264ddf884497bbb1d8cd811df)), closes [#606](https://github.com/cacack/gedcom-go/issues/606)
* **validator:** report dates that do not exist, such as 31 FEB ([abf3525](https://github.com/cacack/gedcom-go/commit/abf35258c3083a86b7ca26bae472bb4402b8bb34)), closes [#613](https://github.com/cacack/gedcom-go/issues/613)
* **validator:** skip dual-dated dates in the INVALID_DATE check ([220df9d](https://github.com/cacack/gedcom-go/commit/220df9d52bd9ada1926a291de960d96e66dbdb8e)), closes [#613](https://github.com/cacack/gedcom-go/issues/613)
* **validator:** still report impossible days on dual-dated dates ([03bfbbb](https://github.com/cacack/gedcom-go/commit/03bfbbb1cd5159b079f860acc92b6091dfc10a3f)), closes [#613](https://github.com/cacack/gedcom-go/issues/613)
* **version:** detect GEDCOM 7 patch versions (VERS 7.0.N) as 7.0 ([f94c9f2](https://github.com/cacack/gedcom-go/commit/f94c9f29cac05186e2755ad37041208c934e0863)), closes [#587](https://github.com/cacack/gedcom-go/issues/587)
* **version:** document 7.0.N normalization and pin leading-zero patch ([efdbca5](https://github.com/cacack/gedcom-go/commit/efdbca54b3cecc155113d8a6bac2ffebc207b99c)), closes [#587](https://github.com/cacack/gedcom-go/issues/587)
* **version:** ignore a HEAD record with an XRef in DeclaredVersion ([cea0889](https://github.com/cacack/gedcom-go/commit/cea08894f6e6669afd468eabe7df7b4d6a9dee21)), closes [#579](https://github.com/cacack/gedcom-go/issues/579)


### Documentation

* allow conformance fixes in minor releases and list v3.1.0 changes ([b8e6480](https://github.com/cacack/gedcom-go/commit/b8e64800801058eb5f18b85ade31d8954ab59bec))

## [3.0.0](https://github.com/cacack/gedcom-go/compare/v2.4.0...v3.0.0) (2026-09-27)


### ⚠ BREAKING CHANGES

* **converter:** converting a GEDCOM 7.0 document to 5.5 or 5.5.1 now removes negative assertions from the converted document's Record.Tags and Individual/Family.Events instead of carrying them through. A document with negated events and no raw tags now reports "NO tags" data loss, so ConvertOptions.StrictDataLoss fails on it where it previously succeeded. No signature changed, so make api-check does not flag this.
* **validator:** the validator no longer reports DEATH_BEFORE_BIRTH, MARRIAGE_BEFORE_BIRTH or the other date-logic issues from a GEDCOM 7.0 negative assertion, and QualityReport no longer counts a NO BIRT, NO DEAT or a place under a NO event toward IndividualsWithBirthDate, IndividualsWithDeathDate or IndividualsWithPlaces (so MISSING_BIRTH_DATE now fires for an individual whose only BIRT is negated). Issue counts and coverage figures change for documents carrying NO assertions; no signature changed, so make api-check does not flag this.
* **gedcom:** Individual.BirthEvent, DeathEvent, BirthDate and DeathDate no longer return a negated (IsNegative) event or its date. For an individual whose only BIRT/DEAT is a NO assertion they now return nil; where a NO assertion precedes the real event they return the real one. No signature changed, so make api-check does not flag this. Read Individual.NegativeAssertions() for the NO assertions.
* the module path is now github.com/cacack/gedcom-go/v3. Rewrite imports from .../gedcom-go/v2/... to .../gedcom-go/v3/... and run `go get github.com/cacack/gedcom-go/v3@latest`. See docs/guides/migration-v3.md, "Module path".
* **gedcom:** Individual/Family/Source.RefNumber string is now RefNumbers []RefNumber; MediaObject.RefNumbers is []RefNumber (was []string); Individual/Family/Source/Event.UID string is now UIDs []string (Attribute.UIDs is new). v2's scalar held the LAST value; index 0 of the slice is the FIRST. Read s[len(s)-1] to reproduce v2. See docs/guides/migration-v3.md, "REFN and UID are now slices".
* **gedcom:** Source.RepositoryLink is replaced by the slice Source.RepositoryLinks; range over it. Do not substitute RepositoryLinks[0]: it panics on a source with no REPO, and it is the first link where v2 held the last. SourceRepositoryLink.CallNumbers changes from []string to []*CallNumber, and its MediaType and CallNumberMedia fields are removed -- read each CallNumber's MediaType. StreamingValidator's ORPHANED_REPO Details["field"] now reads RepositoryLinks[N].XRef. See docs/guides/migration-v3.md.
* **validator:** DuplicateConfig.RequireExactSurname is removed (it was never read; delete it). DuplicateConfig.NormalizeNames is replaced by DisableNameNormalization with inverted polarity: NormalizeNames: true becomes nothing, NormalizeNames: false becomes DisableNameNormalization: true. MinNameSimilarity, MinConfidence and MaxBirthYearDiff set to 0 now mean the default rather than zero; use validator.ZeroThreshold for an explicit zero. DefaultDuplicateConfig returns *DuplicateConfig; drop the & at call sites. See docs/guides/migration-v3.md.
* **validator:** validator.ValidationError is removed. Every element Validate returns is a *validator.Issue: replace err.(*validator.ValidationError) with errors.As(err, &issue), Code -> Code, Message -> Message, Line -> LineNumber, XRef -> RecordXRef. The code strings are unchanged and now have constants: "BROKEN_XREF" -> CodeBrokenXRef, "MISSING_REQUIRED_FIELD" -> CodeMissingRequiredField, "EMPTY_FAMILY" -> CodeEmptyFamily. Validate now returns every ValidateAll finding (warnings included at the default strictness), honours all options, and formats errors as Issue.String(); ValidateAll gains the three codes; ConversionReport.ValidationIssues lists the wider set. Broken level-1 FAMC/FAMS/SOUR/HUSB/WIFE/CHIL pointers are reported as ORPHANED_* rather than BROKEN_XREF. See docs/guides/migration-v3.md.
* **gedcom:** gedcom.Address.Phone, .Email and .Website are removed. Read repo.Phone / repo.Email / repo.Website ([]string) instead, with a length check before indexing; REPO FAX is newly available as repo.Fax. On Event, Attribute and Submitter addresses the removed fields were always empty -- use the owner's own Phone/Email slices. repo.Address is now nil for a repository with contact lines but no ADDR. These fields carried no Deprecated marker in v2.5.0 and their replacement exists only in v3; this is a documented exception in docs/guides/migration-v3.md and the api-stability pre-major checklist.
* **gedcom:** gedcom.SourceCitationData.Text changed from string to []*gedcom.SourceText, and SourceCitationData is no longer comparable. Read cite.Data.Text[0].Value after a len check (note Text[0] is the first TEXT line; v2 held the last), or range over every entry. Build with []*gedcom.SourceText{{Value: s}}; use nil for no text. Values now include folded CONT/CONC continuation lines. Tags other than CONT, CONC, MIME, LANG or a _-prefixed extension under DATA.TEXT now produce an UNKNOWN_TAG diagnostic. See docs/guides/migration-v3.md.
* **gedcom:** gedcom.Header.Date changed from time.Time to string. It now holds the raw HEAD.DATE value (e.g. "7 AUG 2026"), or "" when the header has none. Replace IsZero() with == "", and parse with gedcom.ParseDate (then (*Date).ToTime) when a structured value is wanted. A hand-built header with no Tags now emits "1 DATE" when Date is set. See docs/guides/migration-v3.md.
* **gedcom:** gedcom.EventOccupation is removed; use gedcom.AttributeOccupation over Individual.Attributes. Attribute.Type is now gedcom.AttributeType.
* **decoder:** Decode and DecodeWithOptions (StrictMode false, the default) now recover from malformed lines instead of returning nil, err; level jumps are clamped rather than kept; and a document can arrive with an error when no line parses or a read fails partway. Set StrictMode: true on DecodeWithOptions to keep v2 behaviour. See docs/guides/migration-v3.md. Downstream, my-family's internal/gedcom/exporter.go re-decode should switch to StrictMode: true.
* **gedcom:** input that ParseCoordinate and Coordinates.AsDecimal previously accepted now returns an error. "Nnan" was NaN with a nil error; "N1e2" was 100; "N0x1p3" was 8; "N1_0.5" was 10.5. All now error. apidiff reports nothing, since no signature changed -- make api-check is clean for these symbols and lists ParseLatitude/ParseLongitude as compatible additions. A caller that checked the error and trusted the value was already correct and needs no change; it now gets the guarantee it was relying on. A caller that stored one of these spellings has data to fix -- the value was never a GEDCOM coordinate. Recorded in docs/governance/policies/api-stability.md with migration notes in docs/guides/migration-v3.md.
* **gedcom:** Document.Subset always includes the header's submitter record, so every subset gains a record -- including Subset(nil), which previously returned an empty document. The submitter record carries any Address, Phone and Email the source recorded, so those contact details are now present in every extract. The encoder also writes hand-built header fields in grammar order, changing the bytes for any hand-built header even when no Submitter is set. make api-check reports none of this: no signature changes. See docs/guides/migration-v3.md and the semantic-break table in docs/governance/policies/api-stability.md.
* **gedcom:** Individual.SpouseInFamilies changes from []string to []FamilyLink. A range loop needs link.FamilyXRef. A site that only prints or marshals the slice still compiles but changes output, so grep for the field as well as building; see docs/guides/migration-v3.md.
* **gedcom:** gedcom.MediaObject.NoteXRefs no longer contains SNOTE pointers; they appear only in SharedNoteXRefs. make api-check reports nothing for this change and adds no entry to its incompatible-changes list -- both fields keep their name and []string type, and only the values they carry change meaning. That is exactly the semantic break the API stability policy's Semantic Breaks section exists to record, and the entry is added there. A caller reading NoteXRefs alone must now also read SharedNoteXRefs; a caller who concatenated the two and deduped must stop deduping, because the slices are disjoint and a dedup would now discard a genuine repeat. MediaObject.AllNotes follows both and needs no change.
* **gedcom:** the deprecated `Notes []string` field is removed from `Individual`, `Family`, `Source`, `Repository`, `Submitter`, `MediaObject`, `Event`, `Attribute`, `SourceCitation`, `LDSOrdinance`, `ChangeDate`, `Association` and `SourceRepositoryLink`. Read `NoteXRefs` (pointers to NOTE/SNOTE records) and `InlineNotes` (note text, CONT/CONC folded), or `AllNotes(doc)` where it is defined. Encoding from the typed model now writes every pointer ahead of every inline note rather than preserving the original interleaved order. See docs/guides/migration-v3.md.
* **gedcom:** gedcom.MediaLink, gedcom.FamilyLink and gedcom.PlaceDetail are no longer comparable with ==. Each gained NoteXRefs and InlineNotes []string fields, and a struct containing a slice cannot be compared. Code that compared these values directly, or used them as map keys, must compare the fields it cares about instead. gedcom.Association and gedcom.SourceRepositoryLink already held slices and are unaffected.
* **gedcom:** gedcom.Event.Place and gedcom.Attribute.Place are removed, as are validator.PlaceConsistencyValidator, validator.NewPlaceConsistencyValidator and validator.CodePlaceCarrierMismatch. Read a place with PlaceName() and write one with SetPlaceName(); see docs/guides/migration-v3.md.
* **gedcom:** `gedcom.Event.Tags` is removed. Custom event subtags live on `Record.Tags`, which is authoritative on encode.
* **version:** `version.IsValidVersion(v)` is removed -- use `v.IsValid()`. `version.DetectVersion` returns `gedcom.Version` only; drop the error result.
* **validator:** validator.Issue.Details no longer carries a "line_number" key. Replace strconv.Atoi(issue.Details["line_number"]) with issue.LineNumber. make api-check is clean -- a map key appears in no signature, so apidiff cannot see it disappear and a caller reading the key silently gets "" rather than a compile error. Listed accordingly in the Semantic Breaks section of the API stability policy.
* **gedcom:** gedcom.Family.NumberOfChildren changes from a string field to a method pair. Replace reads with fam.NumberOfChildren() and writes with fam.SetNumberOfChildren(v). On a decoded family, edit the NCHI entry in Record.Tags to change encoded output.
* **gedcom:** gedcom.SourceCitation.Quality changes from int to *int. Replace `cite.Quality` with a nil check plus dereference, and `Quality: 3` with a pointer to 3. nil now means "no QUAY tag"; a pointer to 0 means a real QUAY 0, which v2 could not represent.
* **gedcom:** gedcom.Note.Continuation and gedcom.Note.FullText() are removed. Put the whole body in Note.Text with embedded newlines and let the encoder split it into CONT/CONC -- which also enforces MaxLineLength and prevents an embedded newline forging a record, neither of which a hand split does. Replace note.FullText() with note.Text.
* **converter:** converter.ConvertOptions.PreserveUnknownTags is replaced by ReportPreservedTags and MapEXIDToVendorTags. Set both true where the old field was true; omit both where it was false. A wholly zero &ConvertOptions{} now behaves as DefaultOptions() rather than as all-false.
* **gedcom:** Individual.ParentalFamilies is renamed to FamiliesAsChild and Individual.SpouseFamilies to FamiliesAsSpouse. A caller who had the two transposed will see corrected results, with no compiler signal that the behaviour changed.
* **encoder:** encoder.EncodeOptions.LineEnding now defaults to "\n" when empty. A caller who relied on the empty string producing output with no line separators -- which was unparseable GEDCOM -- gets "\n" instead.
* **validator:** validator.Strictness constants are renumbered. Old: Relaxed=0, Normal=1, Strict=2. New: Normal=0, Relaxed=1, Strict=2. Callers who named the constants are unaffected. A Strictness integer persisted to a config file, database column or API payload changes meaning on upgrade and must be remapped.
* **encoder:** encoder.EncodeOptions.PreserveUnknownTags is replaced by DropUnknownTags with the opposite sense. Delete `PreserveUnknownTags: true` from options literals — it is now the default; set `DropUnknownTags: true` only where dropping was actually wanted.
* **decoder:** decoder.DecodeOptions.MaxNestingDepth and gedcom/testing.WithHeaderTagComparison are removed. Delete the field assignment and delete the argument respectively; neither did anything.
* **gedcom:** Source.RepositoryRef and Source.Repository are removed. Use SourceRepositoryLink instead: RepositoryRef -> RepositoryLink.XRef, Repository -> RepositoryLink.Inline.
* **decoder:** gedcom.ChangeDate, gedcom.LDSOrdinance and gedcom.SourceCitation gained []string note fields and are therefore no longer comparable with ==. Callers comparing these by value must compare the fields they care about instead; pointer comparison is unaffected, and the API hands all three out as pointers.

### Features

* **converter:** split PreserveUnknownTags and fix the zero value ([62a9bd6](https://github.com/cacack/gedcom-go/commit/62a9bd66f36f7060c095550f4e62cfd28f3eb950))
* **decoder:** decode full EVENT_DETAIL on events, attributes and family attributes ([fd7a09c](https://github.com/cacack/gedcom-go/commit/fd7a09c27d633a099aceca25a43c4314833ee2e0))
* **decoder:** honour StrictMode in every decode entry point ([1c876cd](https://github.com/cacack/gedcom-go/commit/1c876cd88423567612d560867e65718cf7110cf3)), closes [#490](https://github.com/cacack/gedcom-go/issues/490)
* **decoder:** honour the two published "will be removed in v3" markers ([01872c7](https://github.com/cacack/gedcom-go/commit/01872c7d0bc420e207d6105c9d560bc6d24c0253))
* **encoder:** invert PreserveUnknownTags to DropUnknownTags ([9721eb1](https://github.com/cacack/gedcom-go/commit/9721eb1bdb77831866a8ededd8b8bac465ff1987))
* **gedcom:** add nil-safe PlaceName accessors on Event and Attribute ([4f5f0cb](https://github.com/cacack/gedcom-go/commit/4f5f0cb5c9e9128fa5cbdb2cb84b7f49903954a0)), closes [#506](https://github.com/cacack/gedcom-go/issues/506)
* **gedcom:** add OccurredEvents/NegativeAssertions helpers ([b7ef852](https://github.com/cacack/gedcom-go/commit/b7ef8524c4d7b9a81084ea004130610841dc6e28))
* **gedcom:** keep every source REPO link and pair each CALN with its MEDI ([18dd31d](https://github.com/cacack/gedcom-go/commit/18dd31d42982d7eb38ed9cd767e89748a1f045cc)), closes [#553](https://github.com/cacack/gedcom-go/issues/553)
* **gedcom:** move Address.Phone/Email/Website to Repository as slices ([b686dff](https://github.com/cacack/gedcom-go/commit/b686dff2dcf32bd20014b7bed2654c4841aa36a2)), closes [#494](https://github.com/cacack/gedcom-go/issues/494) [#508](https://github.com/cacack/gedcom-go/issues/508)
* **gedcom:** partition MediaObject NoteXRefs and SharedNoteXRefs ([1633407](https://github.com/cacack/gedcom-go/commit/16334075335f6001eb30c617eaea0816afa9b5a5)), closes [#499](https://github.com/cacack/gedcom-go/issues/499)
* **gedcom:** promote SpouseInFamilies to []FamilyLink ([6bb2de0](https://github.com/cacack/gedcom-go/commit/6bb2de088ba00460556dc638704da0975c40a9c7)), closes [#534](https://github.com/cacack/gedcom-go/issues/534)
* **gedcom:** remove Event.Tags, which no code path read or wrote ([5be5b45](https://github.com/cacack/gedcom-go/commit/5be5b455b5e75df159abc5ac09b8b277b1b17f22)), closes [#492](https://github.com/cacack/gedcom-go/issues/492)
* **gedcom:** remove EventOccupation and add AttributeType constant set ([92bde0d](https://github.com/cacack/gedcom-go/commit/92bde0d9f21d5750c778e1c23412d0292aa160c7)), closes [#484](https://github.com/cacack/gedcom-go/issues/484)
* **gedcom:** remove Note.Continuation and Note.FullText() ([f38b128](https://github.com/cacack/gedcom-go/commit/f38b12859ca828792f63791ddb03450448d9a87f))
* **gedcom:** remove Source.RepositoryRef and Source.Repository ([2d0effb](https://github.com/cacack/gedcom-go/commit/2d0effbac9845791822cf816fa7b95c4ff8576f8)), closes [#476](https://github.com/cacack/gedcom-go/issues/476)
* **gedcom:** remove the deprecated Notes fields ([9c13e11](https://github.com/cacack/gedcom-go/commit/9c13e11a905a6dfb12e36129fdef85cb679b9251))
* **gedcom:** remove the legacy Event.Place and Attribute.Place scalars ([09aabd3](https://github.com/cacack/gedcom-go/commit/09aabd3aea5ae93e1b6b04a5a120260d367cd238)), closes [#483](https://github.com/cacack/gedcom-go/issues/483)
* **gedcom:** rename ParentalFamilies/SpouseFamilies to state the role ([c8c1499](https://github.com/cacack/gedcom-go/commit/c8c1499bee0c3e9ecb39b9691746d7ccf75402c8))
* **gedcom:** replace Family.NumberOfChildren with an accessor pair ([409106b](https://github.com/cacack/gedcom-go/commit/409106b2c984d26a2b85af4a70b3bb3ce42ca6cf))
* **gedcom:** retype Header.Date to string and populate it ([4417290](https://github.com/cacack/gedcom-go/commit/4417290177c5915737a40e411ba1a605b55aa7c5)), closes [#495](https://github.com/cacack/gedcom-go/issues/495)
* **gedcom:** retype SourceCitation.Quality from int to *int ([7cd1782](https://github.com/cacack/gedcom-go/commit/7cd17828f82ae8c26c8850acf1c51d123fd64703))
* **gedcom:** retype SourceCitationData.Text to []*SourceText ([5e1c4ee](https://github.com/cacack/gedcom-go/commit/5e1c4ee2f1786376d72d744eb230865cba43f58b))
* **gedcom:** split notes on MediaLink, FamilyLink, PlaceDetail, Association and SourceRepositoryLink ([62fb04d](https://github.com/cacack/gedcom-go/commit/62fb04d83fc054b6506197d8966c8ebfb92c030b)), closes [#472](https://github.com/cacack/gedcom-go/issues/472) [#470](https://github.com/cacack/gedcom-go/issues/470)
* **gedcom:** type repeatable REFN and UID as slices ([8ef49e3](https://github.com/cacack/gedcom-go/commit/8ef49e3ebb587186c963881047ae49783481cd8c)), closes [#554](https://github.com/cacack/gedcom-go/issues/554)
* move the module path to github.com/cacack/gedcom-go/v3 ([fe20992](https://github.com/cacack/gedcom-go/commit/fe20992b4c68a07887b378862f4d61cc2f31aaeb)), closes [#516](https://github.com/cacack/gedcom-go/issues/516)
* **validator:** add Issue.LineNumber and populate it where the line is known ([b3130d6](https://github.com/cacack/gedcom-go/commit/b3130d60222b1b2cf772fdf4016e0c33b87598ae))
* **validator:** bound duplicate detection on adversarial input ([7a2a0a7](https://github.com/cacack/gedcom-go/commit/7a2a0a75eb28ee73b523853ccd910933ee852358)), closes [#530](https://github.com/cacack/gedcom-go/issues/530)
* **validator:** flag events whose two place carriers disagree ([29d849a](https://github.com/cacack/gedcom-go/commit/29d849a43c5f8f1fa94ea91ec333356898ab6241)), closes [#519](https://github.com/cacack/gedcom-go/issues/519)
* **validator:** rebuild Validate over ValidateAll and remove ValidationError ([1a5a1d6](https://github.com/cacack/gedcom-go/commit/1a5a1d65c9c082beca2988605e065cc3cf653095))
* **validator:** remove the line_number Details key now LineNumber exists ([5e4bb44](https://github.com/cacack/gedcom-go/commit/5e4bb44e7bd83d273ac7d2c7033a194ae36bd66f))
* **validator:** renumber Strictness so the zero value is Normal ([5dea800](https://github.com/cacack/gedcom-go/commit/5dea800ef569d74c284f76af829cb34075a81fc6))
* **validator:** report overlapping media object note pointers ([64811b6](https://github.com/cacack/gedcom-go/commit/64811b6499f7d4a2fc897b38ab96061d432c7a58)), closes [#536](https://github.com/cacack/gedcom-go/issues/536)
* **version:** remove IsValidVersion and DetectVersion's always-nil error ([52e253d](https://github.com/cacack/gedcom-go/commit/52e253db0ec8b724c20b44e765edae9dceedc683)), closes [#488](https://github.com/cacack/gedcom-go/issues/488)


### Bug Fixes

* **converter:** drop negative assertions on downgrade to 5.5/5.5.1 ([7a7049d](https://github.com/cacack/gedcom-go/commit/7a7049dde60765acc780d3f0e79c2496f133217c))
* **decoder:** keep the text of a non-pointer SNOTE on a media record ([581aa7a](https://github.com/cacack/gedcom-go/commit/581aa7a3a8abcf368cae1611829ec0fbaf98951c))
* **encoder:** default LineEnding so a bare EncodeOptions really is lossless ([e69637e](https://github.com/cacack/gedcom-go/commit/e69637e8b2911137816b56016318a7ae5067046a)), closes [#486](https://github.com/cacack/gedcom-go/issues/486)
* **encoder:** emit PLAC when only PlaceDetail is set ([d860eee](https://github.com/cacack/gedcom-go/commit/d860eee526586c21c144480571f0d74c4f3471c7)), closes [#505](https://github.com/cacack/gedcom-go/issues/505)
* **gedcom:** make BirthEvent and DeathEvent nil-receiver safe ([3e3ae10](https://github.com/cacack/gedcom-go/commit/3e3ae106303f9a58b5d1acbc56bcb5a1bc179ab8))
* **gedcom:** populate Header.Submitter from HEAD.SUBM ([4fc7a5f](https://github.com/cacack/gedcom-go/commit/4fc7a5fbb5f2537deae07e3101d4a6ecbd6b5ca0)), closes [#503](https://github.com/cacack/gedcom-go/issues/503) [#479](https://github.com/cacack/gedcom-go/issues/479)
* **gedcom:** reject non-finite and non-decimal coordinate values ([47649f6](https://github.com/cacack/gedcom-go/commit/47649f69016bdcad199aff8fa34917e78998afd2)), closes [#504](https://github.com/cacack/gedcom-go/issues/504) [#479](https://github.com/cacack/gedcom-go/issues/479)
* **gedcom:** skip negative assertions in birth/death accessors ([b8a2faf](https://github.com/cacack/gedcom-go/commit/b8a2fafdc1fccc7e543e6d774ad425e0be9a8897))
* **validator:** carry the record's line number, and stop overriding zero options ([e06bac9](https://github.com/cacack/gedcom-go/commit/e06bac9d820cee465186a3432ffc0d454071c8a1))
* **validator:** make DuplicateConfig zero values select its defaults ([5e85143](https://github.com/cacack/gedcom-go/commit/5e8514331a813509398556fc656e1574ac2249ea)), closes [#555](https://github.com/cacack/gedcom-go/issues/555)
* **validator:** skip negative assertions in date-logic and quality checks ([2f15a0f](https://github.com/cacack/gedcom-go/commit/2f15a0fe5fd292348cc249664b3d28cd371a718f))


### Performance Improvements

* **validator:** hoist name normalization out of duplicate pair loop ([6e99f5f](https://github.com/cacack/gedcom-go/commit/6e99f5fb6f2cf5a5aa04d5319a2468bb82aabb09)), closes [#529](https://github.com/cacack/gedcom-go/issues/529)

## [2.4.0](https://github.com/cacack/gedcom-go/compare/v2.3.1...v2.4.0) (2026-08-24)


### Features

* **gedcom:** add Attribute.TypeDetail and type FACT into Attributes ([e549a74](https://github.com/cacack/gedcom-go/commit/e549a74fb351d19a3f8212ce930dda85cc2dd7e2)), closes [#386](https://github.com/cacack/gedcom-go/issues/386)


### Bug Fixes

* **charset:** count bare CR as a line break when locating bad bytes ([f0b7d8b](https://github.com/cacack/gedcom-go/commit/f0b7d8b359e64c016d884c301c25167f3713178a)), closes [#376](https://github.com/cacack/gedcom-go/issues/376)
* **charset:** deliver the valid prefix of a rejected chunk ([a7d1b0e](https://github.com/cacack/gedcom-go/commit/a7d1b0e0adc0e7d3fc39259f0552b2cbd95bab6d)), closes [#382](https://github.com/cacack/gedcom-go/issues/382)
* **charset:** report the physical line of an invalid ANSEL byte ([d892c21](https://github.com/cacack/gedcom-go/commit/d892c211270926d28117020cad09c27af563c004)), closes [#403](https://github.com/cacack/gedcom-go/issues/403)
* **converter,merge:** reconcile the other producers of Header.Tags ([2dc3e64](https://github.com/cacack/gedcom-go/commit/2dc3e64aca64b293407f5b6728080d862f273626))
* **converter:** update the version tag, not just the version field ([b6c1183](https://github.com/cacack/gedcom-go/commit/b6c1183fae85386852e1ec5c5cabcfb1687c1660))
* **decoder:** decode individual EVEN into Individual.Events ([acf2887](https://github.com/cacack/gedcom-go/commit/acf28876d07a5e943c555f3354cbd19d3e73f9df)), closes [#378](https://github.com/cacack/gedcom-go/issues/378)
* **decoder:** fold CONT into Note.Text, not just CONC ([986119b](https://github.com/cacack/gedcom-go/commit/986119b53aed70d7d770f984cab8a39f923e6bfe)), closes [#439](https://github.com/cacack/gedcom-go/issues/439) [#442](https://github.com/cacack/gedcom-go/issues/442)
* **decoder:** keep a level-0 HEAD/TRLR line that carries an XRef ([cac4ff8](https://github.com/cacack/gedcom-go/commit/cac4ff8b2cd2d730fb522703c87d080b6781cb54)), closes [#396](https://github.com/cacack/gedcom-go/issues/396)
* **decoder:** keep a recovered XRef on the subordinate tag ([a31b90c](https://github.com/cacack/gedcom-go/commit/a31b90c14873a52a0e335202e3a1bb2935623736)), closes [#395](https://github.com/cacack/gedcom-go/issues/395)
* **decoder:** normalize padded token values after the delimiter fix ([7d545f0](https://github.com/cacack/gedcom-go/commit/7d545f02b3ffdecb19286a34ad8637f2dde337b5)), closes [#426](https://github.com/cacack/gedcom-go/issues/426)
* **decoder:** recognize standard INDI tags instead of UNKNOWN_TAG ([c5d61f5](https://github.com/cacack/gedcom-go/commit/c5d61f56026de04e137bc0b634ad14bb0e7401b4)), closes [#375](https://github.com/cacack/gedcom-go/issues/375)
* **encoder:** write a level-0 record's value, safely ([7901cd7](https://github.com/cacack/gedcom-go/commit/7901cd7310ac36d96f134ccdab2d543860c5f700))
* **encoder:** write a multiline tag value back as CONT lines ([75f5270](https://github.com/cacack/gedcom-go/commit/75f5270375f7ac6476d902271edf2c20f67caf55)), closes [#419](https://github.com/cacack/gedcom-go/issues/419)
* **encoder:** write a nil as nothing instead of panicking ([e51a5d3](https://github.com/cacack/gedcom-go/commit/e51a5d3bc1b927ac3dca4e08f3ac37147a2bc7f4)), closes [#438](https://github.com/cacack/gedcom-go/issues/438)
* **encoder:** write the header the document has, not four fields of it ([d71c35a](https://github.com/cacack/gedcom-go/commit/d71c35a07afa7d8a796611877f41208d9273a358))
* **gedcom:** carry note and external-ID fields through every Clone ([176e386](https://github.com/cacack/gedcom-go/commit/176e386fea07e2cf53388ef0fff20f0744917c9f))
* **gedcom:** compose calendar escapes with date modifiers ([e844494](https://github.com/cacack/gedcom-go/commit/e84449481a74cf5e2a202fb9dbb4850514a84138)), closes [#384](https://github.com/cacack/gedcom-go/issues/384)
* **gedcom:** copy IsInterpreted and InterpretedFrom in cloneDate ([1e9d1fe](https://github.com/cacack/gedcom-go/commit/1e9d1fe34b2be428c57fbf7e1e6f8d53469d1230)), closes [#400](https://github.com/cacack/gedcom-go/issues/400)
* **parser:** consume one delimiter space, not the whole run ([2b393ac](https://github.com/cacack/gedcom-go/commit/2b393acb59515e7d55b79a4ff7a802cba7e7e018)), closes [#426](https://github.com/cacack/gedcom-go/issues/426)
* **parser:** reject levels above 99 and classify drops as INVALID_LEVEL ([a1f09c6](https://github.com/cacack/gedcom-go/commit/a1f09c60f142a29d670f94ab5eb77fdc41a3b534)), closes [#379](https://github.com/cacack/gedcom-go/issues/379)
* **parser:** report and recover a level-0 XRef with no closing @ ([b53c7ad](https://github.com/cacack/gedcom-go/commit/b53c7ad4de99f22fb89fb32eb330f9f4b8db53ba)), closes [#385](https://github.com/cacack/gedcom-go/issues/385)
* **parser:** report and recover XRefs containing a space ([c3c264a](https://github.com/cacack/gedcom-go/commit/c3c264a825210ef09b1248457e745ef0f4400fd4)), closes [#377](https://github.com/cacack/gedcom-go/issues/377)
* **parser:** report the offending byte's physical line on read errors ([25d369d](https://github.com/cacack/gedcom-go/commit/25d369d9be8955c57a8f8efa616f3fecfe8eb729)), closes [#376](https://github.com/cacack/gedcom-go/issues/376)
* **parser:** report the reader error, not the line it truncated ([9b2dea5](https://github.com/cacack/gedcom-go/commit/9b2dea5ecc8fd175e8f2709daff7c845d3152579)), closes [#382](https://github.com/cacack/gedcom-go/issues/382)
* skip nils library-wide instead of panicking on them ([902f70c](https://github.com/cacack/gedcom-go/commit/902f70c54d1e3cb877577088c53ad10c2018ef1e))

## [2.3.1](https://github.com/cacack/gedcom-go/compare/v2.3.0...v2.3.1) (2026-07-19)


### Bug Fixes

* **converter:** escape pointer-shaped EXID value in _FSFTID ([#346](https://github.com/cacack/gedcom-go/issues/346)) ([49c053c](https://github.com/cacack/gedcom-go/commit/49c053c4400fee0e30f09ba8dacb659cccebc4aa))
* **decoder:** fold CONT/CONC under SNOTE TRAN into translation value ([42ae842](https://github.com/cacack/gedcom-go/commit/42ae8420f54caae3f2b0b49b287133c9d2ac125d))
* **decoder:** fold note continuations in O(n) ([#340](https://github.com/cacack/gedcom-go/issues/340)) ([0938546](https://github.com/cacack/gedcom-go/commit/0938546f47ae6623522acd2768f35c47a92c0c6e))
* **gedcom:** round-trip escaping for pointer-shaped _FSFTID values ([0323c47](https://github.com/cacack/gedcom-go/commit/0323c47b8275faebb6b73cae4931d43181577a22))

## [2.3.0](https://github.com/cacack/gedcom-go/compare/v2.2.2...v2.3.0) (2026-07-08)


### Features

* map FamilySearch ARK EXID to _FSFTID on 5.5.x downgrade ([3ff3ed6](https://github.com/cacack/gedcom-go/commit/3ff3ed6c91e1a9e71ff2897a5610bfd07dd7ca63))


### Bug Fixes

* reject EXID blocks with subordinates deeper than the ARK TYPE ([bc9a2cf](https://github.com/cacack/gedcom-go/commit/bc9a2cfe1b2fb79e3d824aaed475b8305d4aefb0))

## [2.2.2](https://github.com/cacack/gedcom-go/compare/v2.2.1...v2.2.2) (2026-07-06)


### Bug Fixes

* **decoder:** fold SNOTE CONT/CONC continuations into SharedNote.Text ([0355670](https://github.com/cacack/gedcom-go/commit/0355670671c4ad5ab5c7f8382929307849fc8c96))
* **encoder:** encode entity-only Note.Text via a safe textToTags split ([344f2cc](https://github.com/cacack/gedcom-go/commit/344f2cca852c88a95594427582319e47d429323a))
* **encoder:** encode multi-line SharedNote.Text on the entity-only path ([56a08f1](https://github.com/cacack/gedcom-go/commit/56a08f129a9d691ee5ee8f67896fa13a97ad8867))

## [2.2.1](https://github.com/cacack/gedcom-go/compare/v2.2.0...v2.2.1) (2026-07-06)


### Bug Fixes

* **encoder:** emit EXID on Individual/Family/Source/Repository/Submitter/Media ([d9f0d16](https://github.com/cacack/gedcom-go/commit/d9f0d1634f7cbacd26cb5f6d56f8733a97db4895))

## [2.2.0](https://github.com/cacack/gedcom-go/compare/v2.1.0...v2.2.0) (2026-06-29)


### Features

* **gedcom:** expose structured source-to-repository link ([45caf53](https://github.com/cacack/gedcom-go/commit/45caf5320c54537e2f97f67d2129e2ce59602ca3)), closes [#289](https://github.com/cacack/gedcom-go/issues/289)
* **gedcom:** split inline notes from shared-note XRefs in record types ([38a6247](https://github.com/cacack/gedcom-go/commit/38a62473f14288ff9edaa68e0669f81cc4d00c66)), closes [#290](https://github.com/cacack/gedcom-go/issues/290)


### Bug Fixes

* **decoder:** route SNOTE through split-note path ([5fdbcbe](https://github.com/cacack/gedcom-go/commit/5fdbcbeb6d78159ed7381da8d883cfa4166aea18))
* **encoder:** encode split note fields when they diverge from legacy Notes ([0df4af1](https://github.com/cacack/gedcom-go/commit/0df4af179c927312daa16fd1d2744e2b75cfdcb1))
* **encoder:** preserve note order and emit split notes for all record types ([40795b2](https://github.com/cacack/gedcom-go/commit/40795b23b311e707916031253fc50fbb0e89a28d))
* **gedcom:** correct source-to-repository link edge cases ([dd486de](https://github.com/cacack/gedcom-go/commit/dd486de7ddf1ed0956e0a07afd8257015f7ae71c))
* **gedcom:** include shared notes in MediaObject.AllNotes ([a5bee5c](https://github.com/cacack/gedcom-go/commit/a5bee5c14698f081a636a9ea5d8386a4121e5c6f))
* **gedcom:** return nil from allNotes when no notes resolve ([b29bc8f](https://github.com/cacack/gedcom-go/commit/b29bc8f123c78ebf36e88d927c86b52a00887f66))

## [2.1.0](https://github.com/cacack/gedcom-go/compare/v2.0.1...v2.1.0) (2026-06-01)


### Features

* **gedcom:** add coordinate decimal-degree helpers ([d62d08b](https://github.com/cacack/gedcom-go/commit/d62d08b01cc21296fc50dd49e60251f41b99721e)), closes [#288](https://github.com/cacack/gedcom-go/issues/288)
* **gedcom:** add RequiresGEDCOM7 and MinimumVersion helpers ([ced5327](https://github.com/cacack/gedcom-go/commit/ced5327c7080bc285bf7bbf84b0359c63ae99729)), closes [#291](https://github.com/cacack/gedcom-go/issues/291)


### Bug Fixes

* **decoder:** preserve custom header tags losslessly ([d3a87dd](https://github.com/cacack/gedcom-go/commit/d3a87ddb4d50b3bd12e6470002a5157aab7e4213))

## [2.0.1](https://github.com/cacack/gedcom-go/compare/v2.0.0...v2.0.1) (2026-05-17)


### Bug Fixes

* **build:** set module path to /v2 to make v2 release installable ([e05301b](https://github.com/cacack/gedcom-go/commit/e05301ba9bb8cf33731f289252313b23b223b3c6))

## [2.0.0](https://github.com/cacack/gedcom-go/compare/v1.2.0...v2.0.0) (2026-05-17)


### ⚠ BREAKING CHANGES

* **validator:** `ValidatorConfig` is no longer comparable with `==` due to the addition of the `SkipRules []string` field. Code that compares `ValidatorConfig` values directly will fail to compile — use field-by-field comparison or `reflect.DeepEqual` instead. ([98b3680](https://github.com/cacack/gedcom-go/commit/98b3680a9b6dc0dd44d5b43fd8795b579afcb935), closes [#156](https://github.com/cacack/gedcom-go/issues/156))


### Features

* **api:** add WithOptions facade variants and ValidateOptions alias ([453e98a](https://github.com/cacack/gedcom-go/commit/453e98a633192f5b918448e34e5ad567342375cc))
* **decoder:** recover from malformed indentation in lenient mode ([3d1e74f](https://github.com/cacack/gedcom-go/commit/3d1e74fecc7bd450c390723199b7fb7e264f8eee)), closes [#216](https://github.com/cacack/gedcom-go/issues/216)
* **encoder:** add `TargetVersion` option to override output GEDCOM version in header ([98b3680](https://github.com/cacack/gedcom-go/commit/98b3680a9b6dc0dd44d5b43fd8795b579afcb935)), closes [#156](https://github.com/cacack/gedcom-go/issues/156)
* **encoder:** add `PreserveUnknownTags` option to filter custom tags (default: `true`) ([98b3680](https://github.com/cacack/gedcom-go/commit/98b3680a9b6dc0dd44d5b43fd8795b579afcb935)), closes [#156](https://github.com/cacack/gedcom-go/issues/156)
* **gedcom:** add graph traversal and subset primitives ([83a1959](https://github.com/cacack/gedcom-go/commit/83a1959ee90da17f2a2f2b50e6f8bafffb5cef4e))
* **gedcom:** add Visit, Apply, IsPointerXRef walker primitives ([2d420dc](https://github.com/cacack/gedcom-go/commit/2d420dc3b47cbe43f5f787e7559cd1693e336f95)), closes [#276](https://github.com/cacack/gedcom-go/issues/276)
* **merge:** add RemapXRefs and Combine primitives ([139913a](https://github.com/cacack/gedcom-go/commit/139913a1273066deccb2525f6db19aefb50fb6ea)), closes [#276](https://github.com/cacack/gedcom-go/issues/276)
* **streaming:** stabilize streaming APIs and harden iterator contracts ([ec8214b](https://github.com/cacack/gedcom-go/commit/ec8214bd5e7d0bf310b71fb37ca12acc6873e701)), closes [#220](https://github.com/cacack/gedcom-go/issues/220)
* **validator:** add `MaxErrors` option to limit number of issues returned (default: `0` = unlimited) ([98b3680](https://github.com/cacack/gedcom-go/commit/98b3680a9b6dc0dd44d5b43fd8795b579afcb935)), closes [#156](https://github.com/cacack/gedcom-go/issues/156)
* **validator:** add `SkipRules` option to exclude specific validation rules by code ([98b3680](https://github.com/cacack/gedcom-go/commit/98b3680a9b6dc0dd44d5b43fd8795b579afcb935)), closes [#156](https://github.com/cacack/gedcom-go/issues/156)


### Bug Fixes

* **gedcom:** address CodeRabbit findings on PR [#279](https://github.com/cacack/gedcom-go/issues/279) ([bfda0c2](https://github.com/cacack/gedcom-go/commit/bfda0c2a7443f5b79707a75e28419d6d614f530c)), closes [#276](https://github.com/cacack/gedcom-go/issues/276)


### Miscellaneous Chores

* bump next release to 2.0.0 ([c4dbc15](https://github.com/cacack/gedcom-go/commit/c4dbc15caef3120d0553f401e2545beec8e6c92f))

## [1.2.0](https://github.com/cacack/gedcom-go/compare/v1.1.0...v1.2.0) (2026-02-09)


### Features

* **converter:** add granular ConversionNote tracking for version transformations ([7366ac6](https://github.com/cacack/gedcom-go/commit/7366ac672d582c5c5ded6c0a84301eb5b43eb3f6))
* **decoder:** add SNOTE handling to parseMediaObject ([91024d4](https://github.com/cacack/gedcom-go/commit/91024d453f688dcc3dbc11f92fdf59d89d3885da))
* **parser:** add Go 1.23 range-over-func iterators ([2e64ac6](https://github.com/cacack/gedcom-go/commit/2e64ac660afac2a2671631636ba256f6783c6fe1))

## [1.1.0](https://github.com/cacack/gedcom-go/compare/v1.0.0...v1.1.0) (2026-01-28)


### Features

* **api:** add top-level convenience API facade ([00029ed](https://github.com/cacack/gedcom-go/commit/00029ed16ae4855b80fff9474a17957bf2414654))
* **decoder:** add GEDCOM 7.0 EXID and SCHMA parsing ([5bdce94](https://github.com/cacack/gedcom-go/commit/5bdce945f422b3f44ccaddae7d78ab0a9018a3bc))
* **decoder:** add lenient parsing mode with diagnostic collection ([390e467](https://github.com/cacack/gedcom-go/commit/390e467a810dd282f4b1a4ba417c7c4649b237e0))
* **gedcom:** implement NO tag for negative assertions (GEDCOM 7.0) ([3081665](https://github.com/cacack/gedcom-go/commit/3081665ef028ccb815f2286c10c7c7de57fc26a5))
* **gedcom:** implement SNOTE (Shared Note) for GEDCOM 7.0 ([acbe0f8](https://github.com/cacack/gedcom-go/commit/acbe0f804739a4741d621187a65fd5bec1282b08))
* **parser,validator:** add INT date modifier and version-aware validation ([94955de](https://github.com/cacack/gedcom-go/commit/94955de7b7f9511335b124e9adc76aa38532e4d8))
* **testing:** add round-trip test helper package ([1784a38](https://github.com/cacack/gedcom-go/commit/1784a38327b3e0b0c09dd9aa7325ac0c9ad5b85e))
* **validator:** add GEDCOM 7.0 encoding validation ([29e4a30](https://github.com/cacack/gedcom-go/commit/29e4a30c7a84c6f1a1f058e9b4c81b66ae034f65))
* **validator:** add SkipEncodingValidation config option ([006069f](https://github.com/cacack/gedcom-go/commit/006069f3b304faeededef9024e70636d094cc48c))


### Bug Fixes

* address CodeRabbit review comments ([bab005c](https://github.com/cacack/gedcom-go/commit/bab005c454d29b6cfcef53e0ff34c2b926aa76b0))
* address CodeRabbit review feedback ([41c92f5](https://github.com/cacack/gedcom-go/commit/41c92f5d42abd2b0df96bfcab1b1947a2994972d))
* **api:** address lint issues in facade implementation ([f1a3f22](https://github.com/cacack/gedcom-go/commit/f1a3f229c6298ba4b1badbe7dfebd8ca7d6b52e4))
* **charset:** handle tiny output buffers in UTF-8 reader ([41f20ec](https://github.com/cacack/gedcom-go/commit/41f20ec5c55ce9e0d3c807e5c290a6a6bf0a71ad))
* **charset:** handle UTF-8 buffer boundary correctly ([0bf149d](https://github.com/cacack/gedcom-go/commit/0bf149d6f6b66db6b410668b6959daf85008c3ea))
* **charset:** return immediately for zero-length read buffer ([5794e37](https://github.com/cacack/gedcom-go/commit/5794e3769465e5f9993ab7bf01a5f059838723bc))
* **charset:** return valid bytes before error on EOF with incomplete UTF-8 ([f2bb667](https://github.com/cacack/gedcom-go/commit/f2bb667ea15c0e4e64a74c4f831004f257187f95))
* **ci:** capture apidiff exit status with set +e ([f46a873](https://github.com/cacack/gedcom-go/commit/f46a873bebdcd37043359c5e9cc20a9ed54174af))
* **ci:** correct apidiff command syntax for module comparison ([e9e26ae](https://github.com/cacack/gedcom-go/commit/e9e26ae3f4623c13bd5774afaf9e92b6012d149b))
* **ci:** download dependencies before running apidiff ([436c67b](https://github.com/cacack/gedcom-go/commit/436c67bdd17183703748e244d085c281055e12ca))
* **ci:** fail when apidiff itself errors ([b6bc0b2](https://github.com/cacack/gedcom-go/commit/b6bc0b27af4c1f374eee9ae677db73ff478e0882))
* **ci:** use clone and API export for apidiff comparison ([0de3072](https://github.com/cacack/gedcom-go/commit/0de3072a25caacee6a03c9816bc5703b9f225f88))
* **decoder:** address CodeRabbit review feedback ([6e7a3f6](https://github.com/cacack/gedcom-go/commit/6e7a3f6d44448508deeee204497998bc3a1f1a2e))
* **decoder:** address lint issues in SCHMA/EXID implementation ([5f27cb9](https://github.com/cacack/gedcom-go/commit/5f27cb9eacb1bb2ae4d5a6f927b46aa11c6b416b))
* **decoder:** validate NO tag has event type before parsing ([f6b3d45](https://github.com/cacack/gedcom-go/commit/f6b3d455529107d158620eed4478eb0797be928c))
* **docs:** address CodeRabbit review feedback ([cb51c53](https://github.com/cacack/gedcom-go/commit/cb51c53f1b3b807fd8094bb2b4e3eacd797a1f05))
* **docs:** clarify compatibility intro text ([e421f12](https://github.com/cacack/gedcom-go/commit/e421f12255c7a23f976d29dfdb7260ce14941e4b))
* **parser,decoder:** address CodeRabbit review feedback ([b6f46fa](https://github.com/cacack/gedcom-go/commit/b6f46faf31bb04b7b8717b8207e91ad394ca2e47))
* **testing:** wire up functional options in round-trip comparison ([0af8183](https://github.com/cacack/gedcom-go/commit/0af81831ce9e9e5b1ebd4a7445bc89ce37d18341))
* **validator:** validate control chars in header string fields ([bb2dbef](https://github.com/cacack/gedcom-go/commit/bb2dbef0ab89aa1cca3e02674fe0a1a991180da5))

## [1.0.0](https://github.com/cacack/gedcom-go/compare/v0.8.1...v1.0.0) (2026-01-19)


### Miscellaneous Chores

* prepare v1.0.0 release ([770219d](https://github.com/cacack/gedcom-go/commit/770219dfebaa918cf1a95f14d7bd597339ce6ec1))

## [0.8.1](https://github.com/cacack/gedcom-go/compare/v0.8.0...v0.8.1) (2026-01-19)


### Bug Fixes

* **makefile:** remove invalid install-staticcheck dependency from lint target ([ab5088a](https://github.com/cacack/gedcom-go/commit/ab5088af47b5b5ac4ea7d85256833861d73cae85))

## [0.8.0](https://github.com/cacack/gedcom-go/compare/v0.7.0...v0.8.0) (2026-01-18)


### Features

* add streaming APIs for memory-efficient large file processing ([dae7bf8](https://github.com/cacack/gedcom-go/commit/dae7bf8b957126182cb94bfd82e1eb0831dc50d7))
* **converter:** add GEDCOM version converter (5.5 &lt;-&gt; 5.5.1 &lt;-&gt; 7.0) ([5b42cd5](https://github.com/cacack/gedcom-go/commit/5b42cd5a84f4b2d12a3e44e410e6a940018b658d))
* **decoder:** add progress callbacks for large file processing ([a81a994](https://github.com/cacack/gedcom-go/commit/a81a9946bffaa24c40a8bc74aa7aa45576a34787))
* **validator:** add custom tag registry for vendor extensions ([4eea4e8](https://github.com/cacack/gedcom-go/commit/4eea4e836087dfc9e9a930a5bb9b0e0625db60ae))


### Bug Fixes

* **ci:** replace deprecated semgrep-action with Docker ([6bce604](https://github.com/cacack/gedcom-go/commit/6bce60426da8c286b81be44212486e13fa737a8a))
* **ci:** resolve security scan failures ([c87883b](https://github.com/cacack/gedcom-go/commit/c87883bdd2c36fd604499570406dd00d127b5023))
* **converter:** address lint and format warnings ([f5c9bb2](https://github.com/cacack/gedcom-go/commit/f5c9bb2f28cf96408e185beda58eeea6d141397f))
* **converter:** address remaining lint warnings ([d56daae](https://github.com/cacack/gedcom-go/commit/d56daaeb5aad3141e16f20a204348d7ba191827e))
* **validator:** address lint issues in test files ([5c796ad](https://github.com/cacack/gedcom-go/commit/5c796adfcb570d313d3fcf2828b10eda772d2ac0))

## [0.7.0](https://github.com/cacack/gedcom-go/compare/v0.6.0...v0.7.0) (2026-01-12)


### Features

* **gedcom:** add relationship traversal API ([00c7a71](https://github.com/cacack/gedcom-go/commit/00c7a716e49eb8bd7f2f839c2f9cb2a3e8d1fc4d))
* **validator:** add enhanced data validation helpers ([8865626](https://github.com/cacack/gedcom-go/commit/886562669e165e9c64566d15f378f4807170c86a)), closes [#38](https://github.com/cacack/gedcom-go/issues/38)


### Bug Fixes

* add .gitattributes to preserve LF line endings on Windows ([33c98c6](https://github.com/cacack/gedcom-go/commit/33c98c68e2efe9e1924d01bbca4c8dc433301a0e))
* mark UTF-16 test files as binary in .gitattributes ([0271274](https://github.com/cacack/gedcom-go/commit/027127476afcf53467c10ee922a17f7d6e3332a9))

## [0.6.0](https://github.com/cacack/gedcom-go/compare/v0.5.0...v0.6.0) (2026-01-03)


### Features

* **encoder:** add CONT/CONC line handling and inline Repository support ([89336e7](https://github.com/cacack/gedcom-go/commit/89336e7266aa042b55015dad5a18eea75a61c327))
* **gedcom:** add Ancestry and FamilySearch GEDCOM extensions ([b9bfe29](https://github.com/cacack/gedcom-go/commit/b9bfe29825978af082fbd75fdc5acfe6b02fd0ab))
* **gedcom:** add GEDCOM 7.0 ASSO/PHRASE and NAME TRAN support ([9b95beb](https://github.com/cacack/gedcom-go/commit/9b95beb6cd6e5eee37494d163dcdbf13e92670b9))
* **gedcom:** add vendor detection from GEDCOM header ([b49ee3c](https://github.com/cacack/gedcom-go/commit/b49ee3c27ce7a384190f1e09f69cbfcaf9e2e129))

## [0.5.0](https://github.com/cacack/gedcom-go/compare/v0.4.0...v0.5.0) (2025-12-26)


### Features

* **charset:** add ANSEL character encoding support ([4264f8a](https://github.com/cacack/gedcom-go/commit/4264f8a6e955410ed2679c198674215a094ce7cd))
* **charset:** add LATIN1 (ISO-8859-1) encoding support ([adf35a1](https://github.com/cacack/gedcom-go/commit/adf35a14589b82f222a42292cff00f607a181144))
* **charset:** add UTF-16 LE/BE encoding support ([d321d51](https://github.com/cacack/gedcom-go/commit/d321d51c3331f490eb9534a5357f69d65f689f98))
* **encoder:** support encoding high-level types ([4d42d94](https://github.com/cacack/gedcom-go/commit/4d42d944696e2be221f0b8b8f2d235eb40be8345))


### Bug Fixes

* **deps:** use golang.org/x/text v0.14.0 for Go 1.21 compatibility ([433e58c](https://github.com/cacack/gedcom-go/commit/433e58c4758f9211c54602a93031e75caba88662))

## [0.4.0](https://github.com/cacack/gedcom-go/compare/v0.3.0...v0.4.0) (2025-12-23)


### Features

* **date:** add calendar conversion with ToGregorian and cross-calendar Compare ([d0b2314](https://github.com/cacack/gedcom-go/commit/d0b23142a7601966d8bc793117b79cfe6c46cde7))
* **date:** add core Gregorian date parsing ([4ee5cc2](https://github.com/cacack/gedcom-go/commit/4ee5cc2eca0827b5ed95f40da4cd96df1143ff15))
* **date:** add core Gregorian date parsing ([39d3115](https://github.com/cacack/gedcom-go/commit/39d31155a9ef8779b5d036f1e04a72bc5991da7a))
* **date:** add Julian, Hebrew, and French Republican calendar parsing ([8e2bb33](https://github.com/cacack/gedcom-go/commit/8e2bb33bd9c8fcdb4654da18d27970f17873eec8))
* **date:** add validation and edge cases (Phase 2) ([6318f5a](https://github.com/cacack/gedcom-go/commit/6318f5a72df5a250f09cea48ef7bbfbc6d684c71))
* **date:** add validation and edge cases (Phase 2) ([692d726](https://github.com/cacack/gedcom-go/commit/692d7267b924de875a2538b1870a0802c7f9d3fc))
* **date:** integrate parsed dates with record types ([4b1e5b4](https://github.com/cacack/gedcom-go/commit/4b1e5b49c632cdbba63409fc8cd854abad8e174f))
* enforce per-package 85% test coverage ([aaf6cf0](https://github.com/cacack/gedcom-go/commit/aaf6cf0d070ef877c63607f8855f483f200704fb))


### Bug Fixes

* **ci:** exempt release-please PRs from title check ([6ca331e](https://github.com/cacack/gedcom-go/commit/6ca331ea088386e265e7d73358df22c95f2d034b))

## [0.3.0](https://github.com/cacack/gedcom-go/compare/v0.2.0...v0.3.0) (2025-12-16)


### Features

* **decoder:** add Submitter, Repository, and Note entity parsing ([3acc118](https://github.com/cacack/gedcom-go/commit/3acc11839f6386b0b1bacf27f8db8692a9015523))
* **decoder:** expand GEDCOM tag support for events, attributes, and structures ([dfc2030](https://github.com/cacack/gedcom-go/commit/dfc20305d24a13ebf2bde49bb438dbf7ebda623c))
* **decoder:** expand GEDCOM tag support for events, attributes, and structures ([3f69ad4](https://github.com/cacack/gedcom-go/commit/3f69ad4da533a60e17328de485ff563480567ceb))
* expand GEDCOM tag support and add entity parsing ([0ddb1ab](https://github.com/cacack/gedcom-go/commit/0ddb1aba84016ff1526b28a694781080bcfd36dc))
* **media:** add GEDCOM 7.0 multimedia support with CROP regions ([689b9e8](https://github.com/cacack/gedcom-go/commit/689b9e89d6f5f7d822c62dd0a6c5024d8748b7cc))
* **media:** add GEDCOM 7.0 multimedia support with CROP regions ([fb32acd](https://github.com/cacack/gedcom-go/commit/fb32acd6f1da98a7ee295e175c4496253f7d7964))


### Bug Fixes

* **ci:** pin gosec to v2.21.4 for Go 1.23 compatibility ([6e901f3](https://github.com/cacack/gedcom-go/commit/6e901f3a6f5eed3eb5a94c99a2dfc505cfdbdc55))
* **ci:** use direct install for security tools ([5599f6d](https://github.com/cacack/gedcom-go/commit/5599f6df113ea534f6a610c9f8b03052faafcbd6))
* **security:** suppress gosec G304 false positives in examples ([0a54a6e](https://github.com/cacack/gedcom-go/commit/0a54a6ec5912d682016d9e56c40c351db2686f2e))
* set go.mod to 1.21 (minimum supported version) ([d8970c3](https://github.com/cacack/gedcom-go/commit/d8970c3432c4dfec22f5f04c90923413e74c8ffe))

## [Unreleased]

### Added

#### Decoder Entity Parsing
- Submitter (`SUBM`) record entity parsing with name, address, and contact details
- Repository (`REPO`) record entity parsing with name and address
- Note (`NOTE`) record entity parsing with text content

#### Source Citations
- Full source citation structure with `PAGE` (page reference), `QUAY` (quality/reliability), and `DATA` subordinates
- Inline source text support via `DATA.TEXT`
- Source citations in individuals, families, and events

#### Individual Events (23+ types)
- Religious events: `BARM`, `BASM`, `BLES`, `CHRA`, `CONF`, `FCOM`
- Life events: `GRAD`, `RETI`, `NATU`, `ORDN`
- Legal/estate events: `PROB`, `WILL`
- Death-related: `CREM`
- All events include subordinate parsing: `TYPE`, `CAUS`, `AGE`, `AGNC`

#### Individual Attributes
- Full attribute parsing: `CAST`, `DSCR`, `EDUC`, `IDNO`, `NATI`, `SSN`, `TITL`, `RELI`
- Family statistics: `NCHI`, `NMR`, `PROP`

#### LDS Ordinances
- Individual ordinances: `BAPL`, `CONL`, `ENDL`, `SLGC`
- Family ordinances: `SLGS`
- Status, temple, and date subordinates

#### Pedigree Linkage (PEDI)
- `FamilyLink` struct to capture pedigree type for child relationships
- Support for `birth`, `adopted`, `foster`, `sealing` relationship types

#### Personal Name Extensions
- `NICK` (nickname) support
- `SPFX` (surname prefix: von, de, van der)
- `TYPE` (name type: birth, married, aka)

#### Associations
- `ASSO` tag parsing with `IndividualXRef` and `ROLE`
- Role support: `GODP`, `WITN`, `FATH`, `MOTH`, etc.

#### Place Structure
- `FORM` (place format) parsing
- `MAP` with `LATI`/`LONG` coordinates

#### Metadata
- `CHAN` (change date) with timestamp
- `CREA` (creation date, GEDCOM 7.0)
- `REFN` (reference number)
- `UID` (unique identifier)

#### Family Events
- Marriage-related: `MARB`, `MARC`, `MARL`, `MARS`
- `DIVF` (divorce filing)

#### Event Subordinates
- Address structure (`ADDR`) for events
- Administrative tags: `RESN`, `UID`, `SDATE`

### Changed
- `Individual.ChildInFamilies` changed from `[]string` to `[]FamilyLink`
- `Individual.Sources` replaced with `SourceCitations []*SourceCitation`
- `Family.Sources` replaced with `SourceCitations []*SourceCitation`

### Testing
- Comprehensive tests for all new entity types
- Security scanning integration

## [0.1.0] - 2025-01-20

### Added

#### Core Functionality
- Complete GEDCOM parser supporting versions 5.5, 5.5.1, and 7.0
- Stream-based parsing for efficient memory usage with large files
- Comprehensive validation against GEDCOM specifications
- Character encoding support (UTF-8, ANSEL, ASCII, LATIN1, UNICODE)
- UTF-8 validation with BOM (Byte Order Mark) removal
- GEDCOM file encoding/writing capability
- Cross-reference resolution and validation

#### Packages
- `charset` - Character encoding utilities with UTF-8 validation
- `decoder` - High-level GEDCOM decoding with automatic version detection
- `encoder` - GEDCOM document writing with configurable line endings
- `gedcom` - Core data types (Document, Individual, Family, Source, etc.)
- `parser` - Low-level line parsing with detailed error reporting
- `validator` - Document validation with error categorization
- `version` - GEDCOM version detection (header and heuristic-based)

#### Documentation
- Complete godoc comments for all public APIs
- Package-level documentation with usage examples
- Comprehensive CONTRIBUTING.md with:
  - Development environment setup
  - Code standards and style guidelines
  - Testing requirements (85% minimum, 90% target)
  - Pull request and issue templates
- Project roadmap in docs/TODO.md
- Four example programs:
  - `examples/parse` - Basic GEDCOM parsing and information display
  - `examples/encode` - Programmatic GEDCOM document creation
  - `examples/query` - Navigating and querying genealogy data
  - `examples/validate` - GEDCOM file validation

#### Testing
- Comprehensive test suite with >90% coverage across all packages:
  - charset: 100.0% coverage
  - gedcom: 100.0% coverage
  - encoder: 95.7% coverage
  - validator: 94.4% coverage
  - parser: 94.3% coverage
  - decoder: 92.1% coverage
  - version: 87.5% coverage
- Table-driven tests for edge cases
- Integration tests with real GEDCOM files
- Error handling and validation tests

### Changed

- **BREAKING**: Module path changed from `github.com/elliotchance/go-gedcom` to `github.com/cacack/gedcom-go`
  - Users must update import statements when upgrading
  - Example: `import "github.com/cacack/gedcom-go/decoder"`

### Technical Details

#### Supported GEDCOM Versions
- GEDCOM 5.5 (genealogical data standard)
- GEDCOM 5.5.1 (enhanced version with additional tags)
- GEDCOM 7.0 (latest specification)

#### Character Encodings
- UTF-8 (recommended, with BOM support)
- ANSEL (legacy genealogy encoding)
- ASCII
- LATIN1
- UNICODE

#### Key Features
- Zero external dependencies (uses only Go standard library)
- Detailed error reporting with line numbers and context
- Cross-reference (XRef) lookup and validation
- Helper methods for common queries (Individuals(), Families(), Sources())
- Configurable encoding options (line endings, etc.)
- Malformed file handling with clear error messages

### Requirements

- Go 1.21 or later

### Installation

```bash
go get github.com/cacack/gedcom-go
```

### Quick Start

```go
package main

import (
    "fmt"
    "log"
    "os"

    "github.com/cacack/gedcom-go/decoder"
)

func main() {
    f, err := os.Open("family.ged")
    if err != nil {
        log.Fatal(err)
    }
    defer f.Close()

    doc, err := decoder.Decode(f)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Found %d individuals\n", len(doc.Individuals()))
}
```

---

## Release Process

This release represents the initial public version of gedcom-go, providing
a solid foundation for GEDCOM file processing in Go with:

- Production-ready parser and validator
- Comprehensive test coverage
- Complete documentation
- Real-world examples
- Clear contribution guidelines

Future releases will focus on:
- Performance optimization
- Enhanced query APIs
- Additional export formats (JSON, XML)
- Merge/diff capabilities

[0.1.0]: https://github.com/cacack/gedcom-go/releases/tag/v0.1.0
