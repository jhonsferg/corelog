package phone

// countryTable is the source of the country list. One country per line:
//
//	ISO|name (es)|dial code|NANP area codes (comma)|trunk prefixes (comma)|national length (min-max)|example
//
// Trunk prefixes are the domestic dialing prefixes that are never part of the international number
// (for example "0" in the United Kingdom). Countries where a leading zero belongs to the number (Italy)
// have no trunk prefix. The national length is only filled where it is fixed and well known; every
// number is additionally bound to 7-15 digits in total (E.164).
const countryTable = `AD|Andorra|376|||6-9|
AE|United Arab Emirates|971||0|8-9|501234567
AF|Afghanistan|93||0|9|
AG|Antigua & Barbuda|1|268||10|2684641234
AI|Anguilla|1|264||10|2642351234
AL|Albania|355||0|8-9|
AM|Armenia|374||0|8|
AO|Angola|244|||9|
AQ|Antarctica|672|||5-6|
AR|Argentina|54||0|10-11|1123456789
AS|American Samoa|1|684||10|6847331234
AT|Austria|43||0|9-13|
AU|Australia|61||0|9|412345678
AW|Aruba|297|||7|
AX|Aland Islands|358||0|5-10|
AZ|Azerbaijan|994||0|9|
BA|Bosnia & Herzegovina|387||0|8|
BB|Barbados|1|246||10|2462501234
BD|Bangladesh|880||0|10|
BE|Belgium|32||0|8-9|
BF|Burkina Faso|226|||8|
BG|Bulgaria|359||0|8-9|
BH|Bahrain|973|||8|
BI|Burundi|257|||8|
BJ|Benin|229|||8|
BL|St. Barthélemy|590||0|9|
BM|Bermuda|1|441||10|4413701234
BN|Brunei|673|||7|
BO|Bolivia|591|||8|71234567
BQ|Caribbean Netherlands|599|||7|
BR|Brazil|55||0|10-11|11912345678
BS|Bahamas|1|242||10|2423591234
BT|Bhutan|975|||8|
BV|Bouvet Island|47|||8|
BW|Botswana|267|||7-8|
BY|Belarus|375||80|9|
BZ|Belize|501|||7|
CA|Canada|1|||10|4165550123
CC|Cocos (Keeling) Islands|61||0|9|
CD|Congo - Kinshasa|243||0|9|
CF|Central African Republic|236|||8|
CG|Congo - Brazzaville|242|||9|
CH|Switzerland|41||0|9|
CI|Ivory Coast|225|||8-10|
CK|Cook Islands|682|||5|
CL|Chile|56|||9|912345678
CM|Cameroon|237|||9|
CN|China|86||0|11|13812345678
CO|Colombia|57|||10|3101234567
CR|Costa Rica|506|||8|83123456
CU|Cuba|53||0|8|51234567
CV|Cape Verde|238|||7|
CW|Curaçao|599|||7-8|
CX|Christmas Island|61||0|9|
CY|Cyprus|357|||8|
CZ|Czechia|420|||9|
DE|Germany|49||0|7-13|
DJ|Djibouti|253|||8|
DK|Denmark|45|||8|
DM|Dominica|1|767||10|7672251234
DO|Dominican Republic|1|809,829,849||10|8092345678
DZ|Algeria|213||0|9|
EC|Ecuador|593||0|9|991234567
EE|Estonia|372|||7-8|
EG|Egypt|20||0|10|
EH|Western Sahara|212||0|9|
ER|Eritrea|291|||7|
ES|Spain|34|||9|612345678
ET|Ethiopia|251||0|9|
FI|Finland|358||0|5-11|
FJ|Fiji|679|||7|
FK|Falkland Islands|500|||5|
FM|Micronesia|691|||7|
FO|Faroe Islands|298|||6|
FR|France|33||0|9|612345678
GA|Gabon|241|||7-8|
GB|United Kingdom|44||0|10|7911123456
GD|Grenada|1|473||10|4734031234
GE|Georgia|995||0|9|
GF|French Guiana|594||0|9|
GG|Guernsey|44||0|10|
GH|Ghana|233||0|9|
GI|Gibraltar|350|||8|
GL|Greenland|299|||6|
GM|Gambia|220|||7|
GN|Guinea|224|||9|
GP|Guadeloupe|590||0|9|
GQ|Equatorial Guinea|240|||9|
GR|Greece|30|||10|
GS|South Georgia & South Sandwich Islands|500|||5|
GT|Guatemala|502|||8|51234567
GU|Guam|1|671||10|6713001234
GW|Guinea-Bissau|245|||7|
GY|Guyana|592|||7|
HK|Hong Kong|852|||8|
HM|Heard & McDonald Islands|672|||5-6|
HN|Honduras|504|||8|91234567
HR|Croatia|385||0|8-9|
HT|Haiti|509|||8|
HU|Hungary|36||06|8-9|
ID|Indonesia|62||0|9-11|
IE|Ireland|353||0|7-9|
IL|Israel|972||0|8-9|
IM|Isle of Man|44||0|10|
IN|India|91||0|10|9123456789
IO|British Indian Ocean Territory|246|||7|
IQ|Iraq|964||0|9-10|
IR|Iran|98||0|10|
IS|Iceland|354|||7|
IT|Italy|39|||6-11|3123456789
JE|Jersey|44||0|10|
JM|Jamaica|1|876,658||10|8762101234
JO|Jordan|962||0|8-9|
JP|Japan|81||0|9-10|
KE|Kenya|254||0|9|
KG|Kyrgyzstan|996||0|9|
KH|Cambodia|855||0|8-9|
KI|Kiribati|686|||5|
KM|Comoros|269|||7|
KN|St. Kitts & Nevis|1|869||10|8692361234
KP|North Korea|850||0|8-10|
KR|South Korea|82||0|9-10|
KW|Kuwait|965|||8|
KY|Cayman Islands|1|345||10|3453231234
KZ|Kazakhstan|7||8|10|
LA|Laos|856||0|8-10|
LB|Lebanon|961||0|7-8|
LC|St. Lucia|1|758||10|7582841234
LI|Liechtenstein|423|||7|
LK|Sri Lanka|94||0|9|
LR|Liberia|231|||7-8|
LS|Lesotho|266|||8|
LT|Lithuania|370||8|8|
LU|Luxembourg|352|||6-9|
LV|Latvia|371|||8|
LY|Libya|218||0|9|
MA|Morocco|212||0|9|
MC|Monaco|377||0|8-9|
MD|Moldova|373||0|8|
ME|Montenegro|382||0|8|
MF|St. Martin|590||0|9|
MG|Madagascar|261||0|9|
MH|Marshall Islands|692|||7|
MK|Macedonia|389||0|8|
ML|Mali|223|||8|
MM|Myanmar (Burma)|95||0|8-10|
MN|Mongolia|976||0|8|
MO|Macau|853|||8|
MP|Northern Mariana Islands|1|670||10|6702345678
MQ|Martinique|596||0|9|
MR|Mauritania|222|||8|
MS|Montserrat|1|664||10|6644912345
MT|Malta|356|||8|
MU|Mauritius|230|||7-8|
MV|Maldives|960|||7|
MW|Malawi|265||0|7-9|
MX|Mexico|52|||10|5512345678
MY|Malaysia|60||0|9-10|
MZ|Mozambique|258|||9|
NA|Namibia|264||0|9|
NC|New Caledonia|687|||6|
NE|Niger|227|||8|
NF|Norfolk Island|672|||6|
NG|Nigeria|234||0|10|
NI|Nicaragua|505|||8|81234567
NL|Netherlands|31||0|9|
NO|Norway|47|||8|
NP|Nepal|977||0|10|
NR|Nauru|674|||7|
NU|Niue|683|||4|
NZ|New Zealand|64||0|8-10|
OM|Oman|968|||8|
PA|Panama|507|||7-8|61234567
PE|Peru|51||0|8-9|912345678
PF|French Polynesia|689|||8|
PG|Papua New Guinea|675|||7-8|
PH|Philippines|63||0|10|
PK|Pakistan|92||0|10|
PL|Poland|48|||9|
PM|St. Pierre & Miquelon|508||0|6|
PN|Pitcairn Islands|64|||8-9|
PR|Puerto Rico|1|787,939||10|7872345678
PS|Palestinian Territories|970||0|9|
PT|Portugal|351|||9|912345678
PW|Palau|680|||7|
PY|Paraguay|595||0|9|
QA|Qatar|974|||8|
RE|Réunion|262||0|9|
RO|Romania|40||0|9|
RS|Serbia|381||0|8-9|
RU|Russia|7||8|10|
RW|Rwanda|250||0|9|
SA|Saudi Arabia|966||0|9|
SB|Solomon Islands|677|||5|
SC|Seychelles|248|||7|
SD|Sudan|249||0|9|
SE|Sweden|46||0|7-9|
SG|Singapore|65|||8|
SH|St. Helena|290|||4-5|
SI|Slovenia|386||0|8|
SJ|Svalbard & Jan Mayen|47|||8|
SK|Slovakia|421||0|9|
SL|Sierra Leone|232||0|8|
SM|San Marino|378|||6-10|
SN|Senegal|221|||9|
SO|Somalia|252|||7-9|
SR|Suriname|597|||6-7|
SS|South Sudan|211||0|9|
ST|São Tomé & Príncipe|239|||7|
SV|El Salvador|503|||8|71234567
SX|Sint Maarten|1|721||10|7215204123
SY|Syria|963||0|8-9|
SZ|Swaziland|268|||8|
TC|Turks & Caicos Islands|1|649||10|6492311234
TD|Chad|235|||8|
TF|French Southern Territories|262|||9|
TG|Togo|228|||8|
TH|Thailand|66||0|8-9|
TJ|Tajikistan|992|||9|
TK|Tokelau|690|||4|
TL|Timor-Leste|670|||7-8|
TM|Turkmenistan|993||8|8|
TN|Tunisia|216|||8|
TO|Tonga|676|||5|
TR|Turkey|90||0|10|
TT|Trinidad & Tobago|1|868||10|8682911234
TV|Tuvalu|688|||5|
TW|Taiwan|886||0|8-9|
TZ|Tanzania|255||0|9|
UA|Ukraine|380||0|9|
UG|Uganda|256||0|9|
UM|U.S. Outlying Islands|1|||10|
US|United States|1|||10|2025550123
UY|Uruguay|598||0|8|
UZ|Uzbekistan|998|||9|
VA|Vatican City|379|||6-10|
VC|St. Vincent & Grenadines|1|784||10|7842661234
VE|Venezuela|58||0|10|4121234567
VG|British Virgin Islands|1|284||10|2843001234
VI|U.S. Virgin Islands|1|340||10|3406421234
VN|Vietnam|84||0|9-10|
VU|Vanuatu|678|||5-7|
WF|Wallis & Futuna|681|||6|
WS|Samoa|685|||5-7|
YE|Yemen|967||0|7-9|
YT|Mayotte|262||0|9|
ZA|South Africa|27||0|9|
ZM|Zambia|260||0|9|
ZW|Zimbabwe|263||0|9|`
