package main

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/anchor_precedence"
	"github.com/typescript-eslint/tsgolint/internal/rules/arguments_order"
	"github.com/typescript-eslint/tsgolint/internal/rules/array_callback_without_return"
	"github.com/typescript-eslint/tsgolint/internal/rules/class_name"
	"github.com/typescript-eslint/tsgolint/internal/rules/concise_regex"
	"github.com/typescript-eslint/tsgolint/internal/rules/disabled_resource_integrity"
	"github.com/typescript-eslint/tsgolint/internal/rules/duplicates_in_character_class"
	"github.com/typescript-eslint/tsgolint/internal/rules/empty_string_repetition"
	"github.com/typescript-eslint/tsgolint/internal/rules/encryption_secure_mode"
	"github.com/typescript-eslint/tsgolint/internal/rules/existing_groups"
	"github.com/typescript-eslint/tsgolint/internal/rules/explicit_test_skip"
	"github.com/typescript-eslint/tsgolint/internal/rules/file_permissions"
	"github.com/typescript-eslint/tsgolint/internal/rules/function_return_type"
	"github.com/typescript-eslint/tsgolint/internal/rules/hardcoded_secret_signatures"
	"github.com/typescript-eslint/tsgolint/internal/rules/hashing"
	"github.com/typescript-eslint/tsgolint/internal/rules/index_of_compare_to_positive_number"
	"github.com/typescript-eslint/tsgolint/internal/rules/jsx_no_leaked_render"
	"github.com/typescript-eslint/tsgolint/internal/rules/link_with_target_blank"
	"github.com/typescript-eslint/tsgolint/internal/rules/links_identical_texts_different_targets"
	"github.com/typescript-eslint/tsgolint/internal/rules/max_switch_cases"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_all_duplicated_branches"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_async_constructor"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_clear_text_protocols"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_collection_size_mischeck"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_duplicate_parameterized_test_case"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_duplicated_branches"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_element_overwrite"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_empty_after_reluctant"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_empty_alternatives"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_empty_collection"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_empty_group"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_empty_parameterized_test_dataset"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_equals_in_for_termination"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_floating_point_equality"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_hardcoded_ip"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_hardcoded_passwords"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_hardcoded_secrets"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_identical_functions"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_ignored_return"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_in_misuse"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_incompatible_assertion_types"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_internal_api_use"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_invariant_returns"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_inverted_boolean_check"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_nested_functions"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_nested_template_literals"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_os_command_from_path"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_redundant_optional"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_selector_parameter"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_small_switch"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_table_as_layout"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_trivial_assertions"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_unused_collection"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_weak_cipher"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_weak_keys"
	"github.com/typescript-eslint/tsgolint/internal/rules/parameterized_tests"
	"github.com/typescript-eslint/tsgolint/internal/rules/post_message"
	"github.com/typescript-eslint/tsgolint/internal/rules/prefer_promise_shorthand"
	"github.com/typescript-eslint/tsgolint/internal/rules/prefer_single_boolean_return"
	"github.com/typescript-eslint/tsgolint/internal/rules/prefer_type_guard"
	"github.com/typescript-eslint/tsgolint/internal/rules/prefer_while"
	"github.com/typescript-eslint/tsgolint/internal/rules/pseudo_random"
	"github.com/typescript-eslint/tsgolint/internal/rules/public_static_readonly"
	"github.com/typescript-eslint/tsgolint/internal/rules/publicly_writable_directories"
	"github.com/typescript-eslint/tsgolint/internal/rules/reduce_initial_value"
	"github.com/typescript-eslint/tsgolint/internal/rules/redundant_type_aliases"
	"github.com/typescript-eslint/tsgolint/internal/rules/regex_complexity"
	"github.com/typescript-eslint/tsgolint/internal/rules/review_blockchain_mnemonic"
	"github.com/typescript-eslint/tsgolint/internal/rules/single_char_in_character_classes"
	"github.com/typescript-eslint/tsgolint/internal/rules/single_character_alternation"
	"github.com/typescript-eslint/tsgolint/internal/rules/slow_regex"
	"github.com/typescript-eslint/tsgolint/internal/rules/sql_queries"
	"github.com/typescript-eslint/tsgolint/internal/rules/stateful_regex"
	"github.com/typescript-eslint/tsgolint/internal/rules/super_linear_regex"
	"github.com/typescript-eslint/tsgolint/internal/rules/synchronous_exception_assertions"
	"github.com/typescript-eslint/tsgolint/internal/rules/synchronous_suite_callback"
	"github.com/typescript-eslint/tsgolint/internal/rules/table_header"
	"github.com/typescript-eslint/tsgolint/internal/rules/table_header_reference"
	"github.com/typescript-eslint/tsgolint/internal/rules/testing_library_prefer_query_by_disappearance"
	"github.com/typescript-eslint/tsgolint/internal/rules/testing_library_query_assertion"
	"github.com/typescript-eslint/tsgolint/internal/rules/unused_named_groups"
	"github.com/typescript-eslint/tsgolint/internal/rules/unverified_certificate"
	"github.com/typescript-eslint/tsgolint/internal/rules/unverified_hostname"
	"github.com/typescript-eslint/tsgolint/internal/rules/updated_loop_counter"
	"github.com/typescript-eslint/tsgolint/internal/rules/use_type_alias"
	"github.com/typescript-eslint/tsgolint/internal/rules/weak_ssl"
)

// Go translations of 86 type-aware SonarJS rules (SonarJS master @ 7d097df4),
// kept out of main.go so upstream merges never conflict. Same pattern as
// jos_rules.go.
var sonarRules = []rule.Rule{
	// core
	no_ignored_return.NoIgnoredReturnRule,                               // S2201
	arguments_order.ArgumentsOrderRule,                                  // S2234
	no_in_misuse.NoInMisuseRule,                                         // S4619
	existing_groups.ExistingGroupsRule,                                  // S6328
	unused_named_groups.UnusedNamedGroupsRule,                           // S5860
	reduce_initial_value.ReduceInitialValueRule,                         // S6959
	jsx_no_leaked_render.JsxNoLeakedRenderRule,                          // S6439
	synchronous_exception_assertions.SynchronousExceptionAssertionsRule, // S9072
	no_incompatible_assertion_types.NoIncompatibleAssertionTypesRule,    // S5845
	// typed, no native cover
	array_callback_without_return.ArrayCallbackWithoutReturnRule,           // S3796
	index_of_compare_to_positive_number.IndexOfCompareToPositiveNumberRule, // S2692
	no_async_constructor.NoAsyncConstructorRule,                            // S7059
	// real bug class
	no_collection_size_mischeck.NoCollectionSizeMischeckRule, // S3981
	// security guards
	sql_queries.SqlQueriesRule,                                    // S2077
	disabled_resource_integrity.DisabledResourceIntegrityRule,     // S5725
	post_message.PostMessageRule,                                  // S2819
	publicly_writable_directories.PubliclyWritableDirectoriesRule, // S5443
	no_hardcoded_ip.NoHardcodedIpRule,                             // S1313
	// style
	no_selector_parameter.NoSelectorParameterRule,              // S2301
	no_redundant_optional.NoRedundantOptionalRule,              // S4782
	function_return_type.FunctionReturnTypeRule,                // S3800
	no_inverted_boolean_check.NoInvertedBooleanCheckRule,       // S1940
	prefer_single_boolean_return.PreferSingleBooleanReturnRule, // S1126
	prefer_while.PreferWhileRule,                               // S1264
	public_static_readonly.PublicStaticReadonlyRule,            // S1444
	use_type_alias.UseTypeAliasRule,                            // S4323
	// tier 1: already caught bugs in J-OS
	no_clear_text_protocols.NoClearTextProtocolsRule, // S5332
	no_invariant_returns.NoInvariantReturnsRule,      // S3516
	super_linear_regex.SuperLinearRegexRule,          // S8786
	updated_loop_counter.UpdatedLoopCounterRule,      // S2310
	// tier 2: real bug class, high value
	empty_string_repetition.EmptyStringRepetitionRule,         // S5842
	hardcoded_secret_signatures.HardcodedSecretSignaturesRule, // S6437
	no_all_duplicated_branches.NoAllDuplicatedBranchesRule,    // S3923
	no_duplicated_branches.NoDuplicatedBranchesRule,           // S1871
	no_element_overwrite.NoElementOverwriteRule,               // S4143
	no_hardcoded_passwords.NoHardcodedPasswordsRule,           // S2068
	no_hardcoded_secrets.NoHardcodedSecretsRule,               // S6418
	pseudo_random.PseudoRandomRule,                            // S2245
	stateful_regex.StatefulRegexRule,                          // S6351
	slow_regex.SlowRegexRule,                                  // S5852
	// tier 3: real bug class, lower value
	encryption_secure_mode.EncryptionSecureModeRule,                                            // S5542
	file_permissions.FilePermissionsRule,                                                       // S2612
	hashing.HashingRule,                                                                        // S4790
	links_identical_texts_different_targets.LinksIdenticalTextsDifferentTargetsRule,            // S1101
	no_empty_collection.NoEmptyCollectionRule,                                                  // S4158
	no_table_as_layout.NoTableAsLayoutRule,                                                     // S5257
	no_unused_collection.NoUnusedCollectionRule,                                                // S4030
	no_weak_cipher.NoWeakCipherRule,                                                            // S5547
	no_weak_keys.NoWeakKeysRule,                                                                // S4426
	table_header.TableHeaderRule,                                                               // S5256
	table_header_reference.TableHeaderReferenceRule,                                            // S5260
	testing_library_prefer_query_by_disappearance.TestingLibraryPreferQueryByDisappearanceRule, // S9153
	testing_library_query_assertion.TestingLibraryQueryAssertionRule,                           // S9027
	unverified_certificate.UnverifiedCertificateRule,                                           // S4830
	unverified_hostname.UnverifiedHostnameRule,                                                 // S5527
	weak_ssl.WeakSslRule,                                                                       // S4423
	// tier 4: style or low value
	anchor_precedence.AnchorPrecedenceRule,                                    // S5850
	class_name.ClassNameRule,                                                  // S101
	concise_regex.ConciseRegexRule,                                            // S6353
	duplicates_in_character_class.DuplicatesInCharacterClassRule,              // S5869
	explicit_test_skip.ExplicitTestSkipRule,                                   // S8968
	link_with_target_blank.LinkWithTargetBlankRule,                            // S5148
	max_switch_cases.MaxSwitchCasesRule,                                       // S1479
	no_duplicate_parameterized_test_case.NoDuplicateParameterizedTestCaseRule, // S9078
	no_empty_after_reluctant.NoEmptyAfterReluctantRule,                        // S6019
	no_empty_alternatives.NoEmptyAlternativesRule,                             // S6323
	no_empty_group.NoEmptyGroupRule,                                           // S6331
	no_empty_parameterized_test_dataset.NoEmptyParameterizedTestDatasetRule,   // S8998
	no_equals_in_for_termination.NoEqualsInForTerminationRule,                 // S888
	no_floating_point_equality.NoFloatingPointEqualityRule,                    // S1244
	no_identical_functions.NoIdenticalFunctionsRule,                           // S4144
	no_internal_api_use.NoInternalApiUseRule,                                  // S6627
	no_nested_functions.NoNestedFunctionsRule,                                 // S2004
	no_nested_template_literals.NoNestedTemplateLiteralsRule,                  // S4624
	no_os_command_from_path.NoOsCommandFromPathRule,                           // S4036
	no_small_switch.NoSmallSwitchRule,                                         // S1301
	no_trivial_assertions.NoTrivialAssertionsRule,                             // S5914
	parameterized_tests.ParameterizedTestsRule,                                // S5976
	prefer_promise_shorthand.PreferPromiseShorthandRule,                       // S4634
	prefer_type_guard.PreferTypeGuardRule,                                     // S4322
	redundant_type_aliases.RedundantTypeAliasesRule,                           // S6564
	regex_complexity.RegexComplexityRule,                                      // S5843
	review_blockchain_mnemonic.ReviewBlockchainMnemonicRule,                   // S7639
	single_char_in_character_classes.SingleCharInCharacterClassesRule,         // S6397
	single_character_alternation.SingleCharacterAlternationRule,               // S6035
	synchronous_suite_callback.SynchronousSuiteCallbackRule,                   // S8785
}

func init() {
	for _, r := range sonarRules {
		allRules = append(allRules, r)
		allRulesByName[r.Name] = r
	}
}
