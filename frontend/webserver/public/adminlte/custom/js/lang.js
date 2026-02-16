
$(function () {
  // Assume this global state is fetched from the backend
  let globalSwitchState = document.querySelector('meta[name="lang"]').getAttribute("content");

  let globalSwitchStateValue = false
  if( globalSwitchState =="true"){
      globalSwitchStateValue = true
  }else{
      globalSwitchStateValue = false
  }

  // Initialize the switch with actual backend state
  $('#toggle-switch').prop('checked', globalSwitchStateValue).bootstrapSwitch({
    onText: 'EN',
    offText: 'SW'
  });

  // Listen for switch toggle
  $('#toggle-switch').on('switchChange.bootstrapSwitch', function (event, state) {
    // state = true (ON), false (OFF)
    let status = state ? 'EN' : 'SW';
    $.ajax({
      url: '/auth/user/change-lang', // Replace with your backend route
      method: 'POST',
      data: { lang: status },
      success: function (response) {
        location.reload();
      },
      error: function (xhr) {
        console.error('Request failed:', xhr);
        // Optionally revert switch state on error
        $('#toggle-switch').bootstrapSwitch('state', !state, true);
      }
    });
  });
});