 (function () {
    let timeout = 10 * 60 * 1000/2; // 10 minutes
    let warningTime = 1 * 60 * 1000; // 1 minutes before logout
    let timer, warningTimer;
  
    function resetTimer() {
      clearTimeout(timer);
      clearTimeout(warningTimer);
  
      warningTimer = setTimeout(showWarning, timeout - warningTime);
      timer = setTimeout(logout, timeout);
    }
  
    function showWarning() {
      Swal.fire({
        title: "Are you still there?",
        text: "You will be logged out in 1 minutes due to inactivity.",
        icon: "warning",
        showCancelButton: true,
        confirmButtonText: "Stay Logged In",
        cancelButtonText: "Log Out Now",
      }).then((result) => {
        if (result.isConfirmed) {
          resetTimer(); // User wants to stay logged in
        } else {
          logout(); // User chooses to log out immediately
        }
      });
    }
  
    function logout() {
      fetch("/auth/sqastz/logout", { method: "GET" }) // Call backend logout route
        .then(() => {
          Swal.fire({
            title: "Session Expired",
            text: "You have been logged out due to inactivity.",
            icon: "info",
            timer: 3000,
            timerProgressBar: true,
            showConfirmButton: false,
          }).then(() => {
            window.location.href = "/auth/sqastz/login"; // Redirect to login page
          });
        })
        .catch(() => {
          window.location.href = "/auth/sqastz/login"; // Fallback redirect
        });
    }
  
    document.addEventListener("mousemove", resetTimer);
    document.addEventListener("keydown", resetTimer);
    document.addEventListener("click", resetTimer);
    document.addEventListener("scroll", resetTimer);
  
    resetTimer(); // Initialize timer on page load
  })();
  
  
  