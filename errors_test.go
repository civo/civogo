package civogo

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"testing"
)

// assertDecodedError checks that err is exactly want wrapped around msg, so a
// test fails if decodeError picks a different error whose name happens to
// share a prefix or string value with want.
func assertDecodedError(t *testing.T, err, want error, msg string) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("got %v, want it to match %v", err, want)
	}
	if wantText := want.Error() + ": " + msg; err.Error() != wantText {
		t.Errorf("got error %q, want %q", err.Error(), wantText)
	}
}

func TestDecodeErrorMapsAPICodes(t *testing.T) {
	tests := []struct {
		code string
		want error
	}{
		{"region_unavailable", RegionUnavailableError},
		{"database_kubernetes_cluster_invalid", DatabaseKubernetesClusterInvalidError},
		{"disabled_service", DisabledServiceError},
		{"civostatsd_record_failed", CivoStatsdRecordFailedError},
		{"authentication_failed", AuthenticationFailedError},
		{"cannot_rescue_new_volume", CannotRescueNewVolumeError},
		{"cannot_restore_new_volume", CannotRestoreNewVolumeError},
		{"cannot_scale_already_rescaling_cluster", CannotScaleAlreadyRescalingClusterError},
		{"database_account_destroy", DatabaseAccountDestroyError},
		{"database_account_not_found", DatabaseAccountNotFoundError},
		{"database_account_access_denied", DatabaseAccountAccessDeniedError},
		{"database_creating_account", DatabaseCreatingAccountError},
		{"database_updating_account", DatabaseUpdatingAccountError},
		{"database_account_stats", DatabaseAccountStatsError},
		{"database_action_listing", DatabaseActionListingError},
		{"database_action_create", DatabaseActionCreateError},
		{"database_api_key_create", DatabaseAPIKeyCreateError},
		{"database_api_key_duplicate", DatabaseAPIKeyDuplicateError},
		{"database_api_key_not_found", DatabaseAPIKeyNotFoundError},
		{"database_api_key_destroy", DatabaseAPIkeyDestroyError},
		{"database_audit_log_listing", DatabaseAuditLogListingError},
		{"database_blueprint_not_found", DatabaseBlueprintNotFoundError},
		{"database_blueprint_delete_failed", DatabaseBlueprintDeleteFailedError},
		{"database_blueprint_create", DatabaseBlueprintCreateError},
		{"database_blueprint_update", DatabaseBlueprintUpdateError},
		{"parameter_empty_volume_id", ParameterEmptyVolumeIDError},
		{"parameter_empty_openstack_volume_id", ParameterEmptyOpenstackVolumeIDError},
		{"database_change_api_key", DatabaseChangeAPIKeyError},
		{"database_charge_listing", DatabaseChargeListingError},
		{"database_connection_failed", DatabaseConnectionFailedError},
		{"database_dns_domain_create", DatabaseDNSDomainCreateError},
		{"database_dns_domain_update", DatabaseDNSDomainUpdateError},
		{"database_dns_domain_duplicate_name", DatabaseDNSDomainDuplicateNameError},
		{"database_dns_domain_not_found", DatabaseDNSDomainNotFoundError},
		{"database_dns_record_create", DatabaseDNSRecordCreateError},
		{"database_dns_record_not_found", DatabaseDNSRecordNotFoundError},
		{"database_dns_record_update", DatabaseDNSRecordUpdateError},
		{"database_firewall_create", DatabaseFirewallCreateError},
		{"database_firewall_duplicate_name", DatabaseFirewallDuplicateNameError},
		{"database_firewall_rules_invalid_params", DatabaseFirewallRulesInvalidParams},
		{"database_firewall_mismatch", DatabaseFirewallMismatchError},
		{"database_firewall_not_found", DatabaseFirewallNotFoundError},
		{"database_firewall_save_failed", DatabaseFirewallSaveFailedError},
		{"database_firewall_delete_failed", DatabaseFirewallDeleteFailedError},
		{"database_firewall_rule_create", DatabaseFirewallRuleCreateError},
		{"database_firewall_rule_delete_failed", DatabaseFirewallRuleDeleteFailedError},
		{"database_firewall_rules_find", DatabaseFirewallRulesFindError},
		{"database_cannot_manage_cluster_instance", DatabaseCannotManageClusterInstanceError},
		{"database_old_instance_find", DatabaseOldInstanceFindError},
		{"database_cannot_move_ip", DatabaseCannotMoveIPError},
		{"database_ip_find", DatabaseIPFindError},
		{"database_listing_accounts", DatabaseListingAccountsError},
		{"database_listing_firewalls", DatabaseListingFirewallsError},
		{"database_listing_dns_domains", DatabaseListingDNSDomainsError},
		{"database_listing_memberships", DatabaseListingMembershipsError},
		{"database_loadbalancer_not_found", DatabaseLoadBalancerNotFoundError},
		{"database_loadbalancer_exists", DatabaseLoadBalancerExistsError},
		{"database_loadbalancer_save_failed", DatabaseLoadBalancerSaveError},
		{"database_loadbalancer_deleted_failed", DatabaseLoadBalancerDeleteError},
		{"database_loadbalancer_duplicate_name", DatabaseLoadBalancerDuplicateError},
		{"database_loadbalancer_update_failed", DatabaseLoadBalancerUpdateError},
		{"database_membership_cannot_delete", DatabaseMembershipCannotDeleteError},
		{"database_memberships_grant_access", DatabaseMembershipsGrantAccessError},
		{"database_memberships_invalid_invitation", DatabaseMembershipsInvalidInvitationError},
		{"database_memberships_invalid_status", DatabaseMembershipsInvalidStatusError},
		{"database_memberships_not_found", DatabaseMembershipsNotFoundError},
		{"database_memberships_suspended", DatabaseMembershipsSuspendedError},
		{"database_networks_list", DatabaseNetworksListError},
		{"database_network_create", DatabaseNetworkCreateError},
		{"database_network_exists", DatabaseNetworkExistsError},
		{"database_network_delete_last", DatabaseNetworkDeleteLastError},
		{"database_network_delete_with_instance", DatabaseNetworkDeleteWithInstanceError},
		{"database_network_inuse_by_volumes", DatabaseNetworkInUseByVolumes},
		{"database_network_duplicate_name", DatabaseNetworkDuplicateNameError},
		{"database_network_lookup", DatabaseNetworkLookupError},
		{"database_network_not_found", DatabaseNetworkNotFoundError},
		{"database_network_save", DatabaseNetworkSaveError},
		{"database_private_ip_from_public_ip", DatabasePrivateIPFromPublicIPError},
		{"database_quota_not_found", DatabaseQuotaNotFoundError},
		{"database_quota_update", DatabaseQuotaUpdateError},
		{"database_service_not_found", DatabaseServiceNotFoundError},
		{"database_size_not_found", DatabaseSizeNotFoundError},
		{"database_sizes_list", DatabaseSizesListError},
		{"database_snapshot_cannot_delete_in_use", DatabaseSnapshotCannotDeleteInUseError},
		{"database_snapshot_cannot_replace", DatabaseSnapshotCannotReplaceError},
		{"database_snapshot_create", DatabaseSnapshotCreateError},
		{"database_snapshot_create_instance_not_found", DatabaseSnapshotCreateInstanceNotFoundError},
		{"database_snapshot_create_already_in_process", DatabaseSnapshotCreateAlreadyInProcessError},
		{"database_snapshot_not_found", DatabaseSnapshotNotFoundError},
		{"database_snapshots_list", DatabaseSnapshotsListError},
		{"database_ssh_key_destroy", DatabaseSSHKeyDestroyError},
		{"database_ssh_key_create", DatabaseSSHKeyCreateError},
		{"database_ssh_key_update", DatabaseSSHKeyUpdateError},
		{"database_ssh_key_duplicate_name", DatabaseSSHKeyDuplicateNameError},
		{"database_ssh_key_not_found", DatabaseSSHKeyNotFoundError},
		{"database_team_cannot_delete", DatabaseTeamCannotDeleteError},
		{"database_team_create", DatabaseTeamCreateError},
		{"database_team_listing", DatabaseTeamListingError},
		{"database_team_membership_create", DatabaseTeamMembershipCreateError},
		{"database_team_not_found", DatabaseTeamNotFoundError},
		{"database_template_destroy", DatabaseTemplateDestroyError},
		{"database_template_not_found", DatabaseTemplateNotFoundError},
		{"database_template_update", DatabaseTemplateUpdateError},
		{"database_template_would_conflict", DatabaseTemplateWouldConflictError},
		{"database_image_id_invalid", DatabaseImageIDInvalidError},
		{"database_volume_id_invalid", DatabaseVolumeIDInvalidError},
		{"database_user_already_exists", DatabaseUserAlreadyExistsError},
		{"database_user_new", DatabaseUserNewError},
		{"database_user_confirmed", DatabaseUserConfirmedError},
		{"database_user_suspended", DatabaseUserSuspendedError},
		{"database_user_login_failed", DatabaseUserLoginFailedError},
		{"database_user_no_change_status", DatabaseUserNoChangeStatusError},
		{"database_user_not_found", DatabaseUserNotFoundError},
		{"database_user_password_invalid", DatabaseUserPasswordInvalidError},
		{"database_user_password_securing_failed", DatabaseUserPasswordSecuringFailedError},
		{"database_user_update", DatabaseUserUpdateError},
		{"database_creating_user", DatabaseCreatingUserError},
		{"database_volume_duplicate_name", DatabaseVolumeDuplicateNameError},
		{"database_volume_cannot_multiple_attach", DatabaseVolumeCannotMultipleAttachError},
		{"database_volume_still_attached_cannot_resize", DatabaseVolumeStillAttachedCannotResizeError},
		{"database_volume_not_attached", DatabaseVolumeNotAttachedError},
		{"database_volume_not_found", DatabaseVolumeNotFoundError},
		{"database_volume_delete_failed", DatabaseVolumeDeleteFailedError},
		{"database_webhook_destroy", DatabaseWebhookDestroyError},
		{"database_webhook_not_found", DatabaseWebhookNotFoundError},
		{"database_webhook_update", DatabaseWebhookUpdateError},
		{"database_webhook_would_conflict", DatabaseWebhookWouldConflictError},
		{"openstack_connection_failed", OpenstackConnectionFailedError},
		{"openstack_creating_project", OpenstackCreatingProjectError},
		{"openstack_creating_user", OpenstackCreatingUserError},
		{"openstack_firewall_create", OpenstackFirewallCreateError},
		{"openstack_firewall_destroy", OpenstackFirewallDestroyError},
		{"openstack_firewall_rule_destroy", OpenstackFirewallRuleDestroyError},
		{"openstack_instance_create", OpenstackInstanceCreateError},
		{"openstack_instance_destroy", OpenstackInstanceDestroyError},
		{"openstack_instance_find", OpenstackInstanceFindError},
		{"openstack_instance_reboot", OpenstackInstanceRebootError},
		{"openstack_instance_rebuild", OpenstackInstanceRebuildError},
		{"openstack_instance_resize", OpenstackInstanceResizeError},
		{"openstack_instance_restore", OpenstackInstanceRestoreError},
		{"openstack_instance_set_firewall", OpenstackInstanceSetFirewallError},
		{"openstack_instance_start", OpenstackInstanceStartError},
		{"openstack_instance_stop", OpenstackInstanceStopError},
		{"openstack_ip_create", OpenstackIPCreateError},
		{"openstack_network_create_failed", OpenstackNetworkCreateFailedError},
		{"openstack_network_destroy_failed", OpenstackNnetworkDestroyFailedError},
		{"openstack_network_ensure_configured", OpenstackNetworkEnsureConfiguredError},
		{"openstack_public_ip_connect", OpenstackPublicIPConnectError},
		{"openstack_quota_apply", OpenstackQuotaApplyError},
		{"openstack_snapshot_destroy", OpenstackSnapshotDestroyError},
		{"openstack_ssh_key_upload", OpenstackSSHKeyUploadError},
		{"openstack_project_destroy", OpenstackProjectDestroyError},
		{"openstack_project_find", OpenstackProjectFindError},
		{"openstack_user_destroy", OpenstackUserDestroyError},
		{"openstack_url_glance", OpenstackURLGlanceError},
		{"openstack_url_nova", OpenstackURLNovaError},
		{"authentication_invalid_key", AuthenticationInvalidKeyError},
		{"authentication_access_denied", AuthenticationAccessDeniedError},
		{"firewall_duplicate", FirewallDuplicateError},
		{"instance_state_must_be_active_or_shutoff", InstanceStateMustBeActiveOrShutoffError},
		{"marshaling_objects_to_json", MarshalingObjectsToJSONError},
		{"network_create_default", NetworkCreateDefaultError},
		{"network_delete_default", NetworkDeleteDefaultError},
		{"parameter_time_value", ParameterTimeValueError},
		{"parameter_date_range_too_long", ParameterDateRangeTooLongError},
		{"parameter_dns_record_type", ParameterDNSRecordTypeError},
		{"parameter_dns_record_cname_apex", ParameterDNSRecordCnameApexError},
		{"parameter_public_key_empty", ParameterPublicKeyEmptyError},
		{"parameter_date_range", ParameterDateRangeError},
		{"parameter_id_missing", ParameterIDMissingError},
		{"parameter_id_to_integer", ParameterIDToIntegerError},
		{"parameter_image_and_volume_id_missing", ParameterImageAndVolumeIDMissingError},
		{"parameter_label_invalid", ParameterLabelInvalidError},
		{"parameter_name_invalid", ParameterNameInvalidError},
		{"parameter_private_ip_missing", ParameterPrivateIPMissingError},
		{"parameter_public_ip_missing", ParameterPublicIPMissingError},
		{"parameter_size_missing", ParameterSizeMissingError},
		{"parameter_volume_size_incorrect", ParameterVolumeSizeIncorrectError},
		{"parameter_volume_size_must_increase", ParameterVolumeSizeMustIncreaseError},
		{"parameter_snapshot_missing", ParameterSnapshotMissingError},
		{"parameter_snapshot_incorrect_format", ParameterSnapshotIncorrectFormatError},
		{"parameter_start_port_missing", ParameterStartPortMissingError},
		{"database_template_parse_request", DatabaseTemplateParseRequestError},
		{"parameter_value_missing", ParameterValueMissingError},
		{"quota_limit_reached", QuotaLimitReachedError},
		{"sshkey_duplicate", SSHKeyDuplicateError},
		{"volume_invalid_size", VolumeInvalidSizeError},
		{"cannot_resize_volume", CannotResizeVolumeError},
		{"database_kubernetes_application_not_found", DatabaseKubernetesApplicationNotFoundError},
		{"database_kubernetes_application_invalid_plan", DatabaseKubernetesApplicationInvalidPlanError},
		{"database_kubernetes_cluster_duplicate", DatabaseKubernetesClusterDuplicateError},
		{"database_kubernetes_cluster_not_found", DatabaseKubernetesClusterNotFoundError},
		{"database_kubernetes_node_not_found", DatabaseKubernetesNodeNotFoundError},
		{"database_cluster_pool_not_found", DatabaseClusterPoolNotFoundError},
		{"database_cluster_pool_instance_not_found", DatabaseClusterPoolInstanceNotFoundError},
		{"database_cluster_pool_instance_delete_failed", DatabaseClusterPoolInstanceDeleteFailedError},
		{"database_cluster_pool_no_sufficient_instances_available", DatabaseClusterPoolNoSufficientInstancesAvailableError},
		{"database_instance_already_in_rescue_state", DatabaseInstanceAlreadyinRescueStateError},
		{"database_instance_build", DatabaseInstanceBuildError},
		{"database_instance_build_multiple_with_existing_public_ip", DatabaseInstanceBuildMultipleWithExistingPublicIPError},
		{"database_instance_create", DatabaseInstanceCreateError},
		{"database_instance_snapshot_too_big", DatabaseInstanceSnapshotTooBigError},
		{"instance_duplicate", DatabaseInstanceDuplicateError},
		{"database_instance_duplicate_name", DatabaseInstanceDuplicateNameError},
		{"database_instance_list", DatabaseInstanceListError},
		{"database_instance_find", DatabaseInstanceNotFoundError},
		{"database_instance_not_in_openstack", DatabaseInstanceNotInOpenStackError},
		{"account_not_enabled_inc_card", AccountNotEnabledIncCardError},
		{"account_not_enabled_without_card", AccountNotEnabledWithoutCardError},
		{"out_of_capacity", OutOFCapacityError},
		{"cannot_get_console", CannotGetConsoleError},
		{"database_dns_domain_invalid", DatabaseDNSDomainInvalidError},
		{"database_firewall_exists", DatabaseFirewallExistsError},
		{"database_kubernetes_cluster_no_pools", DatabaseKubernetesClusterNoPoolsError},
		{"database_kubernetes_cluster_invalid_version", DatabaseKubernetesClusterInvalidVersionError},
		{"database_namespaces_list", DatabaseNamespacesListError},
		{"database_namespace_create", DatabaseNamespaceCreateError},
		{"database_namespace_exists", DatabaseNamespaceExistsError},
		{"database_namespace_delete_last", DatabaseNamespaceDeleteLastError},
		{"database_namespace_delete_with_instance", DatabaseNamespaceDeleteWithInstanceError},
		{"database_namespace_duplicate_name", DatabaseNamespaceDuplicateNameError},
		{"database_namespace_lookup", DatabaseNamespaceLookupError},
		{"database_namespace_not_found", DatabaseNamespaceNotFoundError},
		{"database_namespace_save", DatabaseNamespaceSaveError},
		{"database_quota_lock_failed", DatabaseQuotaLockFailedError},
		{"database_disk_image_not_found", DatabaseDiskImageNotFoundError},
		{"database_disk_image_not_implemented", DatabaseDiskImageNotImplementedError},
		{"database_template_exists", DatabaseTemplateExistsError},
		{"database_template_save_failed", DatabaseTemplateSaveFailedError},
		{"kubernetes_cluster_invalid_name", KubernetesClusterInvalidNameError},
		{"filestore_not_found", FilestoreNotFoundError},
		{"filestore_invalid_parameter", FilestoreInvalidParameterError},
		{"filestore_already_exists", FilestoreAlreadyExistsError},
		{"filestore_conflict", FilestoreConflictError},
		{"filestore_service_unavailable", FilestoreServiceUnavailableError},
		{"filestore_service_timeout", FilestoreServiceTimeoutError},
		{"filestore_internal_error", FilestoreInternalError},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			body := fmt.Sprintf(`{"code":%q,"reason":"request failed","details":"see logs"}`, tt.code)
			err := decodeError(HTTPError{Code: 400, Status: "400 Bad Request", Reason: body})
			assertDecodedError(t, err, tt.want, "request failed, see logs")
		})
	}
}

func TestDecodeErrorHTTPResponses(t *testing.T) {
	tests := []struct {
		name string
		body string
		want error
		msg  string
	}{
		{
			name: "body is not JSON",
			body: "<html>bad gateway</html>",
			want: ResponseDecodeFailedError,
			msg:  "failed to decode the response expected from the API - status: 400 Bad Request, code: 400, reason: <html>bad gateway</html>",
		},
		{
			name: "status 500",
			body: `{"status":500,"error":"Internal Server Error"}`,
			want: InternalServerError,
			msg:  "internal server error",
		},
		{
			name: "other numeric status falls through to the code",
			body: `{"status":404,"code":"database_network_not_found","reason":"no such network"}`,
			want: DatabaseNetworkNotFoundError,
			msg:  "no such network",
		},
		{
			name: "reason that is not a string",
			body: `{"code":"database_network_not_found","reason":5}`,
			want: DatabaseNetworkNotFoundError,
			msg:  "",
		},
		{
			name: "null reason and details",
			body: `{"code":"database_network_not_found","reason":null,"details":null}`,
			want: DatabaseNetworkNotFoundError,
			msg:  "",
		},
		{
			name: "details that are not a string",
			body: `{"code":"database_network_not_found","reason":"no such network","details":{"id":"n1"}}`,
			want: DatabaseNetworkNotFoundError,
			msg:  "no such network",
		},
		{
			name: "requires authentication",
			body: `{"result":"requires_authentication"}`,
			want: AuthenticationError,
			msg:  "authentication error",
		},
		{
			name: "reason without details",
			body: `{"code":"quota_limit_reached","reason":"quota reached"}`,
			want: QuotaLimitReachedError,
			msg:  "quota reached",
		},
		{
			name: "code without reason",
			body: `{"code":"quota_limit_reached"}`,
			want: QuotaLimitReachedError,
			msg:  "",
		},
		{
			name: "unknown code",
			body: `{"code":"something_new","reason":"new failure"}`,
			want: CommonError,
			msg:  `unknown error response - status: 400 Bad Request, code: 400, reason: {"code":"something_new","reason":"new failure"}`,
		},
		{
			name: "gateway envelope",
			body: `{"error":{"code":404,"status":"NOT_FOUND","message":"database not found"}}`,
			want: DBaaSDatabaseNotFoundError,
			msg:  "database not found",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := decodeError(HTTPError{Code: 400, Status: "400 Bad Request", Reason: tt.body})
			assertDecodedError(t, err, tt.want, tt.msg)
		})
	}
}

func TestDecodeErrorFeatureNotSupported(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   error
		other  error
		msg    string
	}{
		{
			name:   "region",
			status: 403,
			body:   `{"code":"region_feature_not_supported","reason":"This feature is not supported in this region","details":"Feature filestore is not supported in region fra1"}`,
			want:   RegionFeatureNotSupportedError,
			other:  AccountFeatureNotSupportedError,
			msg:    "This feature is not supported in this region, Feature filestore is not supported in region fra1",
		},
		{
			name:   "account",
			status: 400,
			body:   `{"code":"database_account_feature_not_supported","reason":"This feature is not supported for this account","details":"Feature feature/filestore is not supported for account_id 1234"}`,
			want:   AccountFeatureNotSupportedError,
			other:  RegionFeatureNotSupportedError,
			msg:    "This feature is not supported for this account, Feature feature/filestore is not supported for account_id 1234",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := decodeError(HTTPError{Code: tt.status, Status: fmt.Sprintf("%d", tt.status), Reason: tt.body})
			assertDecodedError(t, err, tt.want, tt.msg)
			if errors.Is(err, tt.other) {
				t.Errorf("got %v, want it not to match %v", err, tt.other)
			}
		})
	}
}

func TestDecodeErrorTransportErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want error
		msg  string
	}{
		{
			name: "url error wrapping a network error",
			err:  &url.Error{Op: "Get", URL: "https://api.example.com/v2/ping", Err: &net.OpError{Op: "dial", Err: errors.New("connection refused")}},
			want: TimeoutError,
			msg:  "problem connecting to the API",
		},
		{
			name: "url error wrapping another error",
			err:  &url.Error{Op: "Get", URL: "https://api.example.com/v2/ping", Err: errors.New("plain failure")},
			want: UnknownError,
			msg:  `Get "https://api.example.com/v2/ping": plain failure`,
		},
		{
			name: "network timeout",
			err:  &net.DNSError{Err: "i/o timeout", Name: "api.example.com", IsTimeout: true},
			want: TimeoutError,
			msg:  "network timeout",
		},
		{
			name: "DNS failure",
			err:  &net.DNSError{Err: "no such host", Name: "api.example.com"},
			want: TimeoutError,
			msg:  "DNS error",
		},
		{
			name: "other network error",
			err:  &net.AddrError{Err: "missing port", Addr: "api.example.com"},
			want: UnknownError,
			msg:  "address api.example.com: missing port",
		},
		{
			name: "plain error",
			err:  errors.New("plain failure"),
			want: UnknownError,
			msg:  "plain failure",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertDecodedError(t, decodeError(tt.err), tt.want, tt.msg)
		})
	}
}

func TestDecodeErrorKeepsAlreadyDecodedErrors(t *testing.T) {
	decoded := ZeroMatchesError.wrap(errors.New("unable to find x, zero matches"))
	if got := decodeError(decoded); got != decoded {
		t.Errorf("got %v, want the same error back", got)
	}
}

func TestDecodeErrorNil(t *testing.T) {
	err := decodeError(nil)
	if err.Error() != "UnknownError" || !errors.Is(err, UnknownError) {
		t.Errorf("got %q, want UnknownError", err.Error())
	}
}

func TestWrapErrorUnwrap(t *testing.T) {
	inner := errors.New("inner")
	err := ZeroMatchesError.wrap(inner)
	if errors.Unwrap(err) != inner {
		t.Errorf("Unwrap returned %v, want %v", errors.Unwrap(err), inner)
	}
	if !errors.Is(err, inner) {
		t.Error("expected errors.Is to find the wrapped error")
	}
	if errors.Is(err, MultipleMatchesError) {
		t.Error("expected a ZeroMatchesError not to match MultipleMatchesError")
	}
}

func TestDecodeGatewayErrorMapping(t *testing.T) {
	tests := []struct {
		name     string
		envelope string
		want     error
		msg      string
	}{
		{"database reason", `{"status":"NOT_FOUND","message":"gone","details":[{"reason":"DATABASE_NOT_FOUND"}]}`, DBaaSDatabaseNotFoundError, "gone"},
		{"backup reason", `{"status":"NOT_FOUND","message":"gone","details":[{"reason":"BACKUP_NOT_FOUND"}]}`, DBaaSBackupNotFoundError, "gone"},
		{"network reason", `{"status":"NOT_FOUND","message":"gone","details":[{"reason":"NETWORK_NOT_FOUND"}]}`, DatabaseNetworkNotFoundError, "gone"},
		{"firewall reason", `{"status":"NOT_FOUND","message":"gone","details":[{"reason":"FIREWALL_NOT_FOUND"}]}`, DatabaseFirewallNotFoundError, "gone"},
		{"region reason", `{"status":"FAILED_PRECONDITION","message":"no","details":[{"reason":"REGION_UNAVAILABLE"}]}`, RegionUnavailableError, "no"},
		{"region feature reason", `{"status":"FAILED_PRECONDITION","message":"no","details":[{"reason":"REGION_FEATURE_UNAVAILABLE"}]}`, RegionUnavailableError, "no"},
		{"first non-empty reason wins", `{"status":"NOT_FOUND","message":"gone","details":["text",{"reason":""},{"reason":"BACKUP_NOT_FOUND"},{"reason":"DATABASE_NOT_FOUND"}]}`, DBaaSBackupNotFoundError, "gone"},
		{"unknown reason falls back to status", `{"status":"UNAUTHENTICATED","message":"bad token","details":[{"reason":"OTHER"}]}`, AuthenticationError, "bad token"},
		{"details not a list", `{"status":"RESOURCE_EXHAUSTED","message":"quota","details":{"reason":"DATABASE_NOT_FOUND"}}`, QuotaLimitReachedError, "quota"},
		{"internal status", `{"status":"INTERNAL","message":"oops"}`, InternalServerError, "oops"},
		{"not found status", `{"status":"NOT_FOUND","message":"missing"}`, DBaaSDatabaseNotFoundError, "missing"},
		{"message derived from status", `{"status":"PERMISSION_DENIED"}`, CommonError, "permission denied"},
		{"unknown status", `{"status":"INVALID_ARGUMENT","message":"bad size"}`, CommonError, "bad size"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := `{"error":` + tt.envelope + `}`
			err := decodeError(HTTPError{Code: 400, Status: "400 Bad Request", Reason: body})
			assertDecodedError(t, err, tt.want, tt.msg)
		})
	}
}

func TestDatabaseSizeAndServiceNotFoundAreDistinct(t *testing.T) {
	if errors.Is(DatabaseSizeNotFoundError, DatabaseServiceNotFoundError) {
		t.Errorf("%v matches %v", DatabaseSizeNotFoundError, DatabaseServiceNotFoundError)
	}
}
