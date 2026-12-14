package common

type DashboardServiceResult struct {
	Service   *ServiceResult
	Hosts     []*HostResult
	Endpoints []*EndpointResult
	State     *ServiceStateResult
}
